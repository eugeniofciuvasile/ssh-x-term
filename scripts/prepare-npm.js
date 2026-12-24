#!/usr/bin/env node

// Run after verifying the release manifest. Stage a fresh, self-contained package.
// Registry pages cannot resolve repository-relative documentation or media.
const fs = require('fs');
const path = require('path');
const { renderMarkdown } = require('./release-markdown');
const { version } = require('../package.json');
const root = path.join(__dirname, '..');
const { assetName, expectedDigest } = require('../install');

const tag = 'v' + version;
if (process.argv[2] !== tag) throw new Error('Release tag does not match package.json');
const directory = process.argv[3];
if (!directory) throw new Error('Provide a new package directory');
const manifest = fs.readFileSync(process.argv[4] || 'SHA256SUMS', 'utf8');
for (const platform of ['darwin', 'linux', 'win32']) {
    for (const arch of platform === 'win32' ? ['x64'] : ['arm64', 'x64']) {
        expectedDigest(manifest, assetName(platform, arch));
    }
}

const readme = renderMarkdown(fs.readFileSync(path.join(root, 'README.md'), 'utf8'));
fs.mkdirSync(directory);
for (const name of ['package.json', 'LICENSE', 'index.js', 'install.js']) {
    fs.copyFileSync(path.join(root, name), path.join(directory, name));
}
fs.writeFileSync(path.join(directory, 'README.md'), readme);
fs.writeFileSync(path.join(directory, 'SHA256SUMS'), manifest);
