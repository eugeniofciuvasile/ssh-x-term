const assert = require('node:assert/strict');
const { createHash } = require('node:crypto');
const fs = require('node:fs/promises');
const os = require('node:os');
const path = require('node:path');
const { Readable } = require('node:stream');
const { test } = require('node:test');
const { assetName, expectedDigest, install } = require('../install');

test('packaged checksum must uniquely identify the requested platform', () => {
    const name = assetName('win32', 'x64');
    const hash = 'a'.repeat(64);
    const entry = hash + '  ssh-x-term-windows-amd64.exe\r\n';
    assert.equal(expectedDigest(entry, name), hash);
    assert.throws(() => expectedDigest(entry, assetName('darwin', 'arm64')));
    assert.throws(() => expectedDigest(entry + entry, name));
    assert.throws(() => assetName('win32', 'arm64'));
});

test('publish only a verified complete download', async t => {
    const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'sxt-install-'));
    t.after(() => fs.rm(dir, { recursive: true }));
    const destination = path.join(dir, 'sxt');
    await fs.writeFile(destination, 'previous');
    const expected = createHash('sha256').update('complete').digest('hex');
    await assert.rejects(install(Readable.from(['partial']), destination, expected), /mismatch/);
    const interrupted = Readable.from((async function* () {
        yield 'part';
        throw new Error('disconnected');
    })());
    await assert.rejects(install(interrupted, destination, expected), /disconnected/);
    assert.equal(await fs.readFile(destination, 'utf8'), 'previous');
    await install(Readable.from(['com', 'plete']), destination, expected);
    assert.equal(await fs.readFile(destination, 'utf8'), 'complete');
    assert.deepEqual(await fs.readdir(dir), ['sxt']);
});

test('registry README points to tagged assets and documents', async t => {
    const { execFileSync } = require('node:child_process');
    const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'sxt-package-'));
    t.after(() => fs.rm(dir, { recursive: true }));
    const target = path.join(dir, 'package');
    const manifest = path.join(dir, 'SHA256SUMS');
    const assets = ['linux-amd64', 'linux-arm64', 'darwin-amd64', 'darwin-arm64',
        'windows-amd64.exe'];
    const entries = assets.map(asset => 'a'.repeat(64) + '  ssh-x-term-' + asset);
    await fs.writeFile(manifest, entries.join('\n'));
    const tag = 'v' + require('../package.json').version;
    const script = path.join(__dirname, 'prepare-npm.js');
    execFileSync(process.execPath, [script, tag, target, manifest]);
    const readme = await fs.readFile(path.join(target, 'README.md'), 'utf8');
    const raw = 'https://raw.githubusercontent.com/eugeniofciuvasile/ssh-x-term/' + tag;
    assert.ok(readme.includes('](' + raw + '/media/logo.png)'));
    assert.ok(readme.includes('](' + raw + '/media/workspace.png)](' + raw + '/media/tour-mobile.gif)'));
    for (const name of ['tour-mobile', 'tour-full', 'tour']) {
        assert.ok(readme.includes('](' + raw + '/media/' + name + '.gif)'));
    }
    assert.ok(!/<(?:picture|source|img|video)\b|!\[[^\]]*\]\([^)]*\.gif|\.mp4/i.test(readme));
    for (const source of ['GitHub', 'npm', 'Chocolatey']) {
        assert.ok(readme.includes('![' + source + ' downloads]('));
    }
    assert.ok(!readme.includes('/dist/'));
    assert.deepEqual((await fs.readdir(target)).sort(), [
        'LICENSE', 'README.md', 'SHA256SUMS', 'index.js', 'install.js', 'package.json',
    ]);
    assert.ok(readme.includes('/ssh-x-term/blob/' + tag + '/docs/CONTROLS.md'));
    assert.ok(!readme.includes('#readme/'));
});

test('GitHub release notes link to the tagged guides and tour', () => {
    const { execFileSync } = require('node:child_process');
    const script = path.join(__dirname, 'release-markdown.js');
    const notes = execFileSync(process.execPath, [script], { encoding: 'utf8' });
    const tag = 'v' + require('../package.json').version;
    assert.ok(notes.includes('/blob/' + tag + '/MIGRATION.md'));
    assert.ok(notes.includes('/' + tag + '/media/tour-full.gif)'));
    assert.ok(notes.startsWith('# SSH-X-Term ' + tag.slice(1) + '\n'));
    assert.equal(notes.match(/^# SSH-X-Term /gm).length, 1);
    assert.ok(!/\]\((?!https?:|#)/.test(notes));
});

test('release notes are identical for Windows and Unix checkouts', () => {
    const { releaseNotes } = require('./release-markdown');
    const heading = '# SSH-X-Term ' + require('../package.json').version;
    const entry = heading + '\n\nCurrent changes\n';
    const history = entry + '\n# SSH-X-Term 2.0.0\n\nPrevious changes\n';
    assert.equal(releaseNotes(history), entry);
    assert.equal(releaseNotes(history.replaceAll('\n', '\r\n')), entry);
    assert.throws(() => releaseNotes('# SSH-X-Term 2.0.0\r\n'), /match package.json/);
});
