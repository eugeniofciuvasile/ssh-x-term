package components

import (
	"fmt"
	"strings"
	"time"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// trafficSeries represents a screen-sized chart. Aggregate totals are
// sampled while the overview is open. Per-route rates come from the engine.
type trafficSeries struct {
	id        string
	window    string
	columns   int
	value     [2]string
	start, at time.Time
	totals    [2]int64
	history   [2][]int64
}

func (s *trafficSeries) sample(now time.Time, id string, rt tunnel.RuntimeInfo) {
	totals := [2]int64{rt.BytesIn, rt.BytesOut}
	if s.id != id || rt.Status != tunnel.StatusActive || s.start != rt.StartedAt {
		*s = trafficSeries{id: id, start: rt.StartedAt, at: now, totals: totals}
		return
	}
	elapsed := now.Sub(s.at)
	if elapsed < time.Second {
		return
	}
	for i, n := range totals {
		rate := max(0, int64(float64(n-s.totals[i])/elapsed.Seconds()))
		s.history[i] = append(s.history[i], rate)
		if len(s.history[i]) > 60 {
			s.history[i] = s.history[i][1:]
		}
	}
	s.at, s.totals = now, totals
}

func (s trafficSeries) chart(w int, label string, index int) string {
	samples := s.history[index]
	width := chartWidth(w)
	samples = samples[max(0, len(samples)-width):]
	scale := int64(1)
	for _, n := range samples {
		scale = max(scale, n)
	}
	blocks := []rune("▁▂▃▄▅▆▇█")
	if theme.Plain() {
		blocks = []rune(" .:-=+#@")
	}
	var chart strings.Builder
	empty := "·"
	if theme.Plain() {
		empty = "."
	}
	for _, n := range samples {
		if n == 0 {
			chart.WriteString(empty)
			continue
		}
		chart.WriteRune(blocks[max(1, int(7*float64(n)/float64(scale)))])
	}
	color := theme.P.Accent
	if index == 1 {
		color = theme.P.Link
	}
	left := "  " + theme.Muted(theme.Fit(label, 10))
	if w >= 84 && s.window != "" {
		left += theme.Muted(" · " + s.window)
	}
	pad := theme.Muted(strings.Repeat(empty, width-len(samples)))
	right := pad + theme.Ink(color).Render(chart.String()) +
		theme.Text(theme.Right(s.rateLabel(index), 14)) + "  "
	return theme.Between(left, right, w)
}

// bars draws a bounded, independently scaled four-row history in bytes/sec.
func (s trafficSeries) bars(w int, label string, index int) string {
	samples := s.history[index]
	width := max(1, (w-4)/2)
	samples = samples[max(0, len(samples)-width):]
	peak := int64(1)
	for _, n := range samples {
		peak = max(peak, n)
	}
	value := s.rateLabel(index)
	color := theme.P.Accent
	if index == 1 {
		color = theme.P.Link
	}
	var rows []string
	for y := 3; y >= 0; y-- {
		var line strings.Builder
		for i := 0; i < width; i++ {
			amount := int64(0)
			if offset := i + len(samples) - width; offset >= 0 {
				amount = samples[offset]
			}
			level := int(float64(amount) * 8 / float64(peak))
			if amount > 0 {
				level = max(1, level)
			}
			level -= 2 * y
			symbol := "  "
			switch {
			case level > 1:
				symbol = "██"
			case level == 1:
				symbol = "▄▄"
			case y == 0:
				symbol = "··"
			case i%5 == 0:
				symbol = "· "
			}
			if theme.Plain() {
				symbol = asciiBars.Replace(symbol)
			}
			line.WriteString(symbol)
		}
		rows = append(rows, " "+theme.Ink(color).Render(line.String()))
	}
	if s.window == "" {
		label += " · B/s"
	} else {
		label += " · " + s.window
	}
	return theme.Panel(w, 6, label, value, strings.Join(rows, "\n"), false)
}

var asciiBars = strings.NewReplacer("█", "#", "▄", "=", "·", ".")

func chartWidth(w int) int {
	if w >= 84 {
		return w - 46 // Leave room for the history span.
	}
	return max(1, min(38, w-30))
}

func (s trafficSeries) rateLabel(index int) string {
	if s.value[index] != "" {
		return s.value[index]
	}
	rates := s.history[index]
	if len(rates) == 0 {
		return "Sampling…"
	}
	return formatBytes(rates[len(rates)-1]) + "/s"
}

// refresh reads a fresh snapshot once per measurement or selection change.
// The right-hand label shows the latest rate, independently of chart scaling.
func (s *trafficSeries) refresh(
	engine *tunnel.Engine, key string, rt tunnel.RuntimeInfo, width int,
) {
	if rt.Status == tunnel.StatusActive &&
		s.id == key && s.start == rt.StartedAt && s.at == rt.Rate.At && s.columns == width {
		return
	}
	*s = trafficSeries{
		id: key, start: rt.StartedAt, at: rt.Rate.At, columns: width, window: "Route",
	}
	if rt.Status != tunnel.StatusActive {
		s.value = [2]string{"—", "—"}
		return
	}
	if rt.Rate.At.IsZero() {
		return
	}
	s.value = [2]string{formatBytes(rt.Rate.Forward) + "/s", formatBytes(rt.Rate.Reply) + "/s"}
	history := engine.RouteHistory(key, rt.StartedAt)
	if len(history) == 0 {
		s.window = "Live only"
		return
	}
	s.window = "Route " + sampleSpan(history)
	s.history = peakColumns(history, width)
}

func sampleSpan(history []tunnel.RateSample) string {
	d := history[len(history)-1].At.Sub(history[0].At).Round(time.Second) + time.Second
	if d < time.Minute {
		return d.String()
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}

// peakColumns preserves brief bursts in both directions when many samples
// share one terminal column. The original measurements remain unchanged.
func peakColumns(history []tunnel.RateSample, width int) [2][]int64 {
	n := min(len(history), max(1, width))
	out := [2][]int64{make([]int64, n), make([]int64, n)}
	for i, sample := range history {
		x := i * n / len(history)
		out[0][x] = max(out[0][x], sample.Forward)
		out[1][x] = max(out[1][x], sample.Reply)
	}
	return out
}

func gatewayLabel(rt tunnel.RuntimeInfo) string {
	if rt.GatewayRTT <= 0 {
		return "SSH RTT —"
	}
	if rt.GatewayRTT < time.Millisecond {
		return "SSH RTT <1 ms"
	}
	return fmt.Sprintf("SSH RTT %d ms", rt.GatewayRTT.Round(time.Millisecond).Milliseconds())
}
