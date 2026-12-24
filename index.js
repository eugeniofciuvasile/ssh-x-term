#!/usr/bin/env node

const { spawnSync } = require('child_process');
const os = require('os');
const path = require('path');
const { assetName } = require('./install');

function runBinary() {
    const name = assetName(process.platform, process.arch);
    const binary = path.join(os.homedir(), '.ssh-x-term', name);
    const result = spawnSync(binary, process.argv.slice(2), { stdio: 'inherit' });

    if (result.error) {
        console.error('Unable to launch SXT:', result.error.message);
        process.exitCode = 1;
    } else if (result.signal) {
        process.kill(process.pid, result.signal);
    } else {
        process.exitCode = result.status;
    }
}

if (require.main === module) runBinary();

module.exports = { run: runBinary };
