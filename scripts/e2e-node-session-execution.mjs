#!/usr/bin/env node
/** Resume a live Python-created command through the actual installed Node SDK. */
import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {readFileSync,writeFileSync} from 'node:fs';
import {join,resolve} from 'node:path';
import {pathToFileURL} from 'node:url';

const argument=name=>process.argv[process.argv.indexOf(name)+1];
const root=resolve(argument('--root')),sdkDirectory=resolve(argument('--sdk-directory'));
assert.match(root,/^\/var\/lib\/osv-offline-validation-20261030-[a-z0-9]+$/);
assert(sdkDirectory.startsWith(root+'/'));
const id=argument('--session-id'),commandID=argument('--command-id');
assert.match(id,/^[0-9a-f]{24}$/);assert.match(commandID,/^[0-9a-f]{24}$/);
const source=join(sdkDirectory,'index.js');
const {Client,Session,APIError}=await import(pathToFileURL(source).href);
const config=JSON.parse(readFileSync(join(root,'config.production.json'),'utf8'));
const options={caFile:join(root,'tls/ca.crt'),certFile:join(root,'tls/client.crt'),keyFile:join(root,'tls/client.key'),requestTimeoutMs:10000};
const origin='https://localhost:'+config.listen.split(':').at(-1);
const a=new Client(origin,{...options,token:readFileSync(join(root,'secrets/token'),'utf8')});
const b=new Client(origin,{...options,token:readFileSync(join(root,'secrets/token-b'),'utf8')});
const cases=[];
const check=(name,value)=>{assert(value,name);cases.push(name);};
const session=await a.connectSession(id),initial=await session.info();
check('connect-paused-existing-owner',initial.id===id&&initial.state==='paused'&&initial.leaseRevision>=2);
check('bound-owner-capability',(await session.capabilities()).features.pause_resume===true);
const denied=new Session(b,session.created);
await assert.rejects(denied.resume(),error=>error instanceof APIError&&error.status===404);
cases.push('foreign-resume-not-found');
const repeated=await session.pause();
check('idempotent-pause',repeated.state==='paused'&&repeated.leaseRevision===initial.leaseRevision);
const resumed=await session.resume();
check('same-owner-resume',resumed.id===id&&resumed.state==='running'&&resumed.leaseRevision===repeated.leaseRevision+1);
const command=await session.connectCommand(commandID);
await command.sendStdin(new TextEncoder().encode('go\n'));
cases.push('original-python-command-stdin-acknowledged');
const report={passed:true,suite:'native-execution-node-real-kvm/v1',session_id:id,command_id:commandID,
  cases,case_count:cases.length,installed_sdk_sha256:createHash('sha256').update(readFileSync(source)).digest('hex'),
  performance_gate_evidence:false};
writeFileSync(join(root,'results/native-execution-node.json'),JSON.stringify(report,null,2)+'\n',{mode:0o600});
console.log(JSON.stringify({passed:true,cases:cases.length}));
