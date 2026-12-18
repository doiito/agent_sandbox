import test from 'node:test';
import assert from 'node:assert/strict';
import {Session, ProtocolError, ConfigurationError, TransportError, Sandbox, UnsupportedCapability} from './index.js';

const id='a'.repeat(24), digest='b'.repeat(64);
const wire=(changes={})=>({id,state:'paused',backend:'firecracker-linux',artifact_manifest_sha256:digest,
  created_at:'2026-11-18T00:00:00Z',expires_at:'2026-11-18T00:01:00Z',lease_revision:2,...changes});
function fixture(reply) {
  const calls=[];
  const client={_exchange:async(...args)=>{calls.push(args);return typeof reply==='function'?reply(...args):reply;}};
  return {session:new Session(client,{id,state:'running',backend:'firecracker-linux',artifactManifestSha256:digest}),calls};
}

test('native execution pause resume and paused metadata preserve revisions and empty bodies',async()=>{
  const {session,calls}=fixture((method,path)=>wire(path.endsWith('/resume')?{state:'running',lease_revision:3}:{}));
  assert.equal((await session.pause({requestTimeoutMs:2000})).leaseRevision,2);
  assert.equal((await session.info()).state,'paused');
  assert.equal((await session.setTimeout(1000)).state,'paused');
  assert.equal((await session.resume()).leaseRevision,3);
  assert.deepEqual(calls.map(x=>x[0]),['POST','GET','POST','POST']);
  assert.equal(calls[0][2],undefined);assert.equal(calls[3][2],undefined);assert.equal(calls[0][4],2000);
  assert.equal(session.created.state,'running');
});

test('native execution rejects unbound metadata without replay or inverse operation',async()=>{
  for(const changes of [{id:'c'.repeat(24)},{state:'running'},{backend:'firecracker-osv'},
    {artifact_manifest_sha256:'d'.repeat(64)},{lease_revision:undefined},{lease_revision:0},
    {lease_revision:true},{lease_revision:2**53}]) {
    const {session,calls}=fixture(wire(changes));
    await assert.rejects(session.pause(),ProtocolError);assert.equal(calls.length,1);
  }
});

test('native execution cancellation options and transport uncertainty do not replay',async()=>{
  const {session,calls}=fixture(()=>{throw new TransportError('lost reply');});
  await assert.rejects(session.pause(),TransportError);assert.equal(calls.length,1);assert(calls[0][1].endsWith('/pause'));
  for(const options of [{requestTimeoutMs:0},{unexpected:true},null])await assert.rejects(session.resume(options),ConfigurationError);
  assert.equal(calls.length,1);
  assert.throws(()=>new Sandbox(session).pause(),UnsupportedCapability);
});
