#!/usr/bin/env node

const { createHash } = require('crypto');
const fs = require('fs');
const { promises: files } = fs;
const https = require('https');
const os = require('os');
const path = require('path');
const { pipeline } = require('stream');
const { promisify } = require('util');

const stream = promisify(pipeline);

function assetName(platform, arch) {
    const target = { darwin: 'darwin', linux: 'linux', win32: 'windows' }[platform];
    const cpu = { x64: 'amd64', arm64: 'arm64' }[arch];
    if (!target || !cpu || (platform === 'win32' && arch !== 'x64')) {
        throw new Error('Unsupported platform or architecture: ' + platform + '/' + arch);
    }
    return 'ssh-x-term-' + target + '-' + cpu + (platform === 'win32' ? '.exe' : '');
}

// The release job embeds the authenticated manifest in the npm tarball.
function expectedDigest(manifest, asset) {
    const matches = manifest.split(/\r?\n/)
        .map(line => /^([0-9a-f]{64})  (\S+)$/.exec(line))
        .filter(row => row && row[2] === asset);
    if (matches.length !== 1) throw new Error('Missing or ambiguous checksum for ' + asset);
    return matches[0][1];
}

async function download(url, redirects = 0) {
    if (redirects > 5 || url.protocol !== 'https:') throw new Error('Invalid release redirect');
    const res = await new Promise((resolve, reject) => {
        const request = https.get(url, resolve);
        request.setTimeout(30000, () => request.destroy(new Error('Release download timed out')));
        request.on('error', reject);
    });
    if (res.statusCode === 200) return res;
    res.resume();
    if ([301, 302, 303, 307, 308].includes(res.statusCode) && res.headers.location) {
        return download(new URL(res.headers.location, url), redirects + 1);
    }
    throw new Error('Release download failed with HTTP ' + res.statusCode);
}

// Stage on the destination filesystem so a failed update leaves the last
// working binary intact, even if the response ends partway through.
async function install(response, destination, expected) {
    const dir = await files.mkdtemp(path.join(path.dirname(destination), '.sxt-'));
    const staged = path.join(dir, 'binary');
    try {
        await stream(response, fs.createWriteStream(staged, { flags: 'wx', mode: 0o600 }));
        const hash = createHash('sha256');
        for await (const chunk of fs.createReadStream(staged)) hash.update(chunk);
        if (hash.digest('hex') !== expected) throw new Error('Release checksum mismatch');
        if (process.platform !== 'win32') await files.chmod(staged, 0o755);
        await files.rename(staged, destination);
    } finally {
        await files.unlink(staged).catch(err => { if (err.code !== 'ENOENT') throw err; });
        await files.rmdir(dir);
    }
}

async function main() {
    const name = assetName(process.platform, process.arch);
    const version = require('./package.json').version;
    const base = 'https://github.com/eugeniofciuvasile/ssh-x-term/releases/download/';
    const url = new URL('v' + version + '/' + name, base);
    const manifest = await files.readFile(path.join(__dirname, 'SHA256SUMS'), 'utf8');
    const expected = expectedDigest(manifest, name);
    const dir = path.join(os.homedir(), '.ssh-x-term');
    await files.mkdir(dir, { recursive: true, mode: 0o700 });
    await install(await download(url), path.join(dir, name), expected);
    console.log('Verified and installed ' + name);
}

if (require.main === module) {
    main().catch(err => {
        console.error('SXT installation failed:', err.message);
        process.exitCode = 1;
    });
}

module.exports = { assetName, expectedDigest, install };
