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
        .replaceAll('srcset="./logo.svg"', 'srcset="' + raw + 'logo.svg"')
        .replaceAll('src="./logo.svg"', 'src="' + raw + 'logo.svg"')
        .replace(/\]\((?!https?:|#)([^)]+)\)/g, (_, file) => {
            const base = file.startsWith('media/') ? raw : blob;
            return '](' + base + file + ')';
        });
}

if (require.main === module) {
    const notes = fs.readFileSync(path.join(__dirname, '..', 'CHANGELOG.md'), 'utf8');
    process.stdout.write(renderMarkdown(notes));
}

module.exports = { renderMarkdown };
