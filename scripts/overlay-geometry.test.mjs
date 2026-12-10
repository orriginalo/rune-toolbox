import assert from 'node:assert/strict';
import {clampRect,transformRect} from '../frontend/src/overlay/geometry.ts';
const view={width:1280,height:720},r={x:100,y:180,width:300,height:200};
assert.deepEqual(transformRect(r,50,30,'move',view),{...r,x:150,y:210});
assert.deepEqual(transformRect(r,90,40,'se',view),{...r,width:390,height:240});
const nw=transformRect(r,50,20,'nw',view);assert.equal(nw.x+nw.width,400);assert.equal(nw.y+nw.height,380);
for(const h of ['move','n','ne','e','se','s','sw','w','nw'])for(const [dx,dy] of [[-9000,-9000],[9000,9000]]){const n=transformRect(r,dx,dy,h,view);assert.ok(n.x>=12&&n.y>=80&&n.width>=180&&n.height>=100&&n.x+n.width<=1268&&n.y+n.height<=708,`${h}: ${JSON.stringify(n)}`)}
const small=clampRect({...r,x:900,y:900,width:1600,height:1200},{width:800,height:600});assert.ok(small.x+small.width<=800&&small.y+small.height<=600);
console.log('PASS overlay geometry: drag, eight resize handles, minimums and viewport bounds');
