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
