// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import assert from "node:assert/strict";
import test from "node:test";
import { NativePushSession, readNativeModes } from "../src/index.ts";
import type { NativePushInput, NativePushObservation, NativePushPort } from "../src/index.ts";

const modes = readNativeModes([{"path":"Theme/day.tokens.json", text: JSON.stringify({$extensions:{"com.figma.modeName":"day"}, alias:{$type:"number",$value:"{ink}"}, ink:{$type:"number",$value:1}})}, {"path":"Theme/night.tokens.json", text:JSON.stringify({$extensions:{"com.figma.modeName":"night"}, alias:{$type:"number",$value:"{ink}"}, ink:{$type:"number",$value:2}})}]);
const input: NativePushInput = {modes, collections:[{name:"Theme", base:"day", modes:[{name:"day"},{name:"night"}]}], variableIds:[], modeCapacity:4};

function host() {
  const calls: string[] = [];
  let observation: NativePushObservation = {fileKey:"file", revision:"1",collections:[],variables:[]};
  let failure = "";
  function record(call:string) {
    if (failure === call) throw new Error("native write failed");
    calls.push(call);
  }
  const port: NativePushPort = {
    observe: () => Promise.resolve(structuredClone(observation)),
    createCollection(name) {record(`collection ${name}`); return {id:"c1", defaultModeId:"m1"};},
    renameCollection(id,name) {record(`rename collection ${id} ${name}`);},
    renameMode(collection,id,name) {record(`rename mode ${collection}/${id} ${name}`);},
    createMode(collection,name) {record(`mode ${collection} ${name}`); return "m2";},
    createVariable(collection,name,type) {record(`variable ${collection} ${name} ${type}`); return `v-${name}`;},
    renameVariable(id,name) {record(`rename variable ${id} ${name}`);},
    writeMetadata(id) {record(`metadata ${id}`);},
    writeValue(id,mode,value) {record(`value ${id}/${mode} ${JSON.stringify(value)}`);},
    writeAlias(id,mode,target) {record(`alias ${id}/${mode} ${target}`);},
  };
  return {port,calls,change:(next:NativePushObservation)=>{observation=next;},fail:(call:string)=>{failure=call;}};
}

test("preview performs no writes, aliases bind allocated IDs, and review is single-use",async()=>{
  const native = host();
  const session = new NativePushSession(native.port);
  const review = await session.preview(input);
  assert.deepEqual(native.calls,[]);
  const result = await session.apply(review.id);
  assert.equal(result.failure,undefined);
  assert.deepEqual(native.calls,["collection Theme","rename mode c1/m1 day","mode c1 night","variable c1 alias FLOAT","variable c1 ink FLOAT","metadata v-alias","alias v-alias/m1 v-ink","alias v-alias/m2 v-ink","metadata v-ink","value v-ink/m1 1","value v-ink/m2 2"]);
  assert.equal(result.completed.length,native.calls.length);
  await assert.rejects(session.apply(review.id),/fresh review/);
});

test("refuses changed native snapshot and cannot apply a mutable preview in place of the private plan",async()=>{
  const native = host();
  const session = new NativePushSession(native.port);
  const first = await session.preview(input);
  native.change({fileKey:"file",revision:"2",collections:[],variables:[]});
  await assert.rejects(session.apply(first.id),/changed since preview/);
  assert.deepEqual(native.calls,[]);
  const fresh = await session.preview(input);
  const collection = fresh.plan.collections[0];
  assert.ok(collection);
  Object.assign(collection,{collectionName:"forged"});
  const result = await session.apply(fresh.id);
  assert.equal(result.failure,undefined);
  assert.equal(native.calls[0],"collection Theme");
});

test("preserves existing identities and describes exact partial native writes",async()=>{
  const native=host();
  native.change({fileKey:"file",revision:"1",collections:[{id:"c1",name:"Old",defaultModeId:"m1",modes:[{id:"m1",name:"old-day"},{id:"m2",name:"night"}]}], variables:[{collectionId:"c1",id:"old-ink",name:"old-ink",type:"FLOAT"}]});
  const selected: NativePushInput={...input,identityFileKey:"file",collections:[{name:"Theme",id:"c1",base:"day",modes:[{name:"day",id:"m1"},{name:"night"}]}],variableIds:[{collection:"Theme",name:"ink",id:"old-ink"}]};
  const session=new NativePushSession(native.port);
  const review=await session.preview(selected);
  native.fail("alias v-alias/m2 old-ink");
  const result=await session.apply(review.id);
  assert.match(result.failure?.message??"",/native write failed/);
  assert.match(result.failure?.operation??"",/night/);
  assert.ok(native.calls.includes("rename collection c1 Theme"));
  assert.ok(native.calls.includes("rename variable old-ink ink"));
  assert.ok(native.calls.includes("alias v-alias/m1 old-ink"));
  assert.equal(result.completed.length,native.calls.length);
  assert.ok(!native.calls.includes("value old-ink/m1 1"));
  await assert.rejects(session.apply(review.id),/fresh review/);
});

test("an unchanged existing collection and variable retain their native names and IDs",async()=>{
  const native=host();
  native.change({fileKey:"file",revision:"1",collections:[{id:"c1",name:"Theme",defaultModeId:"m1",modes:[{id:"m1",name:"day"}]}],variables:[{collectionId:"c1",id:"existing-ink",name:"ink",type:"FLOAT"}]});
  const session=new NativePushSession(native.port);
  const result=await session.apply((await session.preview(input)).id);
  assert.equal(result.failure,undefined);
  assert.equal(native.calls.filter(call=>call.startsWith("rename")).length,0);
  assert.ok(native.calls.includes("alias v-alias/m2 existing-ink"));
});

test("records the first native failure even when an API throws a non-Error or returns an invalid ID",async()=>{
  const native=host();
  const noId: NativePushPort={...native.port,createCollection:()=>({id:"",defaultModeId:"m1"})};
  const missing=new NativePushSession(noId);
  const absent=await missing.apply((await missing.preview(input)).id);
  assert.match(absent.failure?.message??"",/did not provide an ID/);
  assert.deepEqual(absent.completed,["create collection Theme"]);
  const throwing=new NativePushSession({...native.port,createCollection:()=>{throw "native exception";}});
  const failed=await throwing.apply((await throwing.preview(input)).id);
  assert.equal(failed.failure?.message,"native exception");
  assert.deepEqual(failed.completed,[]);
});

test("newer previews supersede delayed observations and a pending apply cannot be reused",async()=>{
  const native=host();
  const observation=await native.port.observe();
  const pending: ((value:NativePushObservation)=>void)[]=[];
  const session=new NativePushSession({...native.port,observe:()=>new Promise(resolve=>pending.push(resolve))});
  const older=session.preview(input);
  const newer=session.preview(input);
  const second=pending[1]; assert.ok(second); second(observation);
  const current=await newer;
  const first=pending[0]; assert.ok(first); first(observation);
  await assert.rejects(older,/newer native preview/);
  await assert.rejects(session.apply(current.id+1),/fresh review/);
  const applying=session.apply(current.id);
  await assert.rejects(session.preview(input),/in progress/);
  await assert.rejects(session.apply(current.id),/fresh review/);
  const third=pending[2]; assert.ok(third); third(observation);
  assert.equal((await applying).failure,undefined);
});
