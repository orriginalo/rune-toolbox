import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import vm from 'node:vm';

const source = ['overlay_lifecycle.js','overlay_bridge.js'].map(name => readFileSync(new URL('../internal/modules/'+name,import.meta.url),'utf8')).join('\n');
function fixture() {
  let now=0, serial=0;
  const timers=new Map(), listeners=new Map(), messages=[];
  const nativeTimeout=(fn,delay=0)=>{const id=++serial;timers.set(id,{fn,due:now+Math.max(1,delay)});return id};
  const parent={postMessage:message=>messages.push(message)};
  const context={console, parent, performance:{now:()=>now}, document:{body:{dataset:{}},head:{append(){}},createElement:()=>({}),getAnimations:()=>[]},
    setTimeout:nativeTimeout,clearTimeout:id=>timers.delete(id),requestAnimationFrame:fn=>nativeTimeout(()=>fn(now),16),cancelAnimationFrame:id=>timers.delete(id),
    addEventListener:(name,fn)=>listeners.set(name,fn)};
  context.window=context;
  vm.createContext(context);vm.runInContext(source,context);
  const message=(data,origin='http://host')=>listeners.get('message')({data,origin,source:parent});
  const init=(visible=true,pinned=false)=>message({type:'rune:overlay:init',surface:'overlay',mode:visible&&!pinned?'overlay':'hud',visible,pinned,interactive:visible&&!pinned});
  function advance(ms){const end=now+ms;for(;;){let next;for(const [id,t]of timers)if(t.due<=end&&(!next||t.due<next[1].due))next=[id,t];if(!next)break;now=next[1].due;timers.delete(next[0]);next[1].fn();}now=end;}
  return {context,message,init,advance,messages,timers};
}
const settle=async()=>{for(let i=0;i<12;i++)await Promise.resolve()};
test('hidden widget suspends timeouts, intervals and frames; resume preserves remaining delay without catch-up',async()=>{
  const f=fixture();f.init();await settle();const calls=[];
  f.context.setInterval(value=>calls.push(value),100,'tick');
  f.context.setTimeout(()=>calls.push('timeout'),250);
  f.advance(100);assert.deepEqual(calls,['tick']);
  f.init(false);f.context.requestAnimationFrame(()=>calls.push('frame'));
  f.advance(5000);assert.deepEqual(calls,['tick']);assert.equal(f.context.RuneOverlay.context.paused,true);
  f.init();f.advance(16);assert.deepEqual(calls,['tick','frame']);
  f.advance(84);assert.deepEqual(calls,['tick','frame','tick']);
  f.advance(50);assert.equal(calls.at(-1),'timeout');
});
test('pinned HUD continues updating and timer cancellation works while paused',()=>{
  const f=fixture();f.init(true,true);let ticks=0;
  f.context.setInterval(()=>ticks++,100);f.advance(300);assert.equal(ticks,3);assert.equal(f.context.RuneOverlay.context.paused,false);
  f.init(false);const id=f.context.setTimeout(()=>ticks++,10);f.context.clearInterval(id);f.init(true,true);f.advance(100);assert.equal(ticks,4);
});
test('RPC replies and timeout continue while UI is paused',async()=>{
  const f=fixture();f.init(false);const operation=f.context.RuneOverlay.getSetting('timer_state');await settle();
  const request=f.messages.find(m=>m.type==='rune:overlay:call');f.message({type:'rune:overlay:result',id:request.id,value:42});assert.equal(await operation,42);
  const timeout=f.context.RuneOverlay.getSetting('missing');const rejected=assert.rejects(timeout,/Toolbox не ответил/);await settle();f.advance(15001);await rejected;
});
test('pause resumes only animations it suspended',()=>{
  const f=fixture();f.init();
  const running={playState:'running',pause(){this.playState='paused'},play(){this.playState='running'}};
  const stopped={...running,playState:'paused'};
  f.context.document.getAnimations=()=>[running,stopped];
  f.init(false);assert.equal(running.playState,'paused');
  f.init();assert.equal(running.playState,'running');assert.equal(stopped.playState,'paused');
});
test('before-hide waits for saves and propagates save failures',async()=>{
  const f=fixture();f.init();await settle();
  const remove=f.context.RuneOverlay.onBeforeHide(()=>f.context.RuneOverlay.setSetting('draft','unsaved'));
  f.message({type:'rune:overlay:prepare-hide',id:'hide-1'});await settle();assert.ok(!f.messages.some(m=>m.type==='rune:overlay:hide-ready'));
  const request=f.messages.find(m=>m.method==='setSetting');f.message({type:'rune:overlay:result',id:request.id,value:null});await settle();
  assert.ok(f.messages.some(m=>m.type==='rune:overlay:hide-ready'&&m.id==='hide-1'&&!m.error));
  remove();f.context.RuneOverlay.onBeforeHide(()=>Promise.reject(new Error('disk full')));
  f.message({type:'rune:overlay:prepare-hide',id:'hide-2'});await settle();assert.match(f.messages.find(m=>m.id==='hide-2').error,/disk full/);
});
