// Node 22.18+: node --test tests/tsubasa.test.mjs
import assert from 'node:assert/strict';
import test from 'node:test';
import { tsubasaForm, tsubasaRelease, tsubasaSettings } from '../src/tsubasa.ts';

test('installed build, not just the generation, determines capabilities', () => {
  for (const tag of ['', 'v1.0.0-rc.3', 'v1.312.25', 'v312.25-dev', 'v312.025']) {
    assert.deepEqual(tsubasaRelease(tag), { generation: 0, linkIP: false, autoObfs: false });
  }
  assert.equal(tsubasaRelease('v310.30').linkIP, false);
  assert.equal(tsubasaRelease('v310.34').linkIP, true);
  assert.equal(tsubasaRelease('v310.100').linkIP, true);
  assert.equal(tsubasaRelease('v312.24').autoObfs, false);
  assert.equal(tsubasaRelease('v312.25').autoObfs, true);
  assert.equal(tsubasaRelease('v320.01').autoObfs, true);
});

test('switching target filters the payload without discarding form values', () => {
  const form = tsubasaForm({ tunAddr6: 'fd09::1/64', connWindow: '8M', control: true,
    paths: 4, streamsUdp: true, look: 'quic', lookName: ' example.org ' });
  const payload = tag => tsubasaSettings(form, tsubasaRelease(tag));
  const latest = payload('v312.25');
  assert.equal(latest.obfs, false);
  assert.equal(latest.lookName, 'example.org');
  assert.equal(latest.streamsUdp, true);
  assert.equal(payload('v310.34').obfs, true);
  assert.equal(payload('v310.34').control, true);
  assert.equal(payload('v301.01').tunAddr6, 'fd09::1/64');
  assert.equal(payload('v301.01').paths, 4);
  for (const key of ['look', 'lookName', 'streamsUdp']) assert.ok(!(key in payload('v310.34')));
  for (const key of ['connWindow', 'control', 'reorderDepth']) assert.ok(!(key in payload('v301.01')));
  assert.ok(!('tunAddr6' in payload('')));
  assert.deepEqual(payload('v312.25'), latest);
});

test('disabled streams and FEC omit their dependent options', () => {
  const form = tsubasaForm({ streams: false, streamsUdp: true, tailRepair: false, connWindow: '8M',
    fec: false, fecGen: 16, fecMin: 2, fecTarget: 0.01, lookName: 'stale.example' });
  const payload = tsubasaSettings(form, tsubasaRelease('v312.25'));
  assert.equal(payload.connWindow, '');
  for (const key of ['streamsUdp', 'tailRepair', 'fecGen', 'fecMin', 'fecTarget', 'lookName']) {
    assert.ok(!(key in payload));
  }
});
