// Links in release notes and registry pages must resolve outside the source tree.
const fs = require('fs');
const path = require('path');
const { homepage, version } = require('../package.json');

const tag = 'v' + version;
const repository = homepage.split('#')[0];
const blob = repository + '/blob/' + tag + '/';
const raw = repository.replace('github.com', 'raw.githubusercontent.com') + '/' + tag + '/';

function renderMarkdown(markdown) {
    return markdown
        .replace(/(srcset|src|href)="\.\/(logo\.svg|media\/[^"?]+)(?:\?raw=true)?"/g,
            (_, attr, file) => attr + '="' + raw + file + '"')
        .replace(/\]\((?!https?:|#)([^)]+)\)/g, (_, file) => {
            const target = file.startsWith('media/')
                ? raw + file.replace(/\?raw=true$/, '')
                : blob + file;
            return '](' + target + ')';
        });
}

function releaseNotes(changelog) {
    const [notes] = changelog.replaceAll('\r\n', '\n').split(/\n(?=# SSH-X-Term )/, 1);
    if (notes.split('\n', 1)[0] !== '# SSH-X-Term ' + version) {
        throw new Error('The latest changelog entry must match package.json');
    }
    return renderMarkdown(notes.trimEnd()) + '\n';
}

if (require.main === module) {
    const changelog = fs.readFileSync(path.join(__dirname, '..', 'CHANGELOG.md'), 'utf8');
    process.stdout.write(releaseNotes(changelog));
}

module.exports = { renderMarkdown, releaseNotes };
