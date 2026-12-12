import test from 'node:test'
import assert from 'node:assert/strict'
import {lifetimeFraction} from '../frontend/src/notifications/lifetime.ts'
test('notification bar uses the backend deadline, including late first rendering',()=>{
 const item={updatedAt:1000,expiresAt:5000}
 assert.equal(lifetimeFraction(item,1000),1)
 assert.equal(lifetimeFraction(item,2000),.75)
 assert.equal(lifetimeFraction(item,4000),.25)
 assert.equal(lifetimeFraction(item,5000),0)
 assert.equal(lifetimeFraction(item,6000),0)
 assert.equal(lifetimeFraction(item,500),1)
 assert.equal(lifetimeFraction({updatedAt:1000,expiresAt:1000},1000),0)
})
test('neighbour removal and unrelated snapshot updates do not reset lifetime',()=>{
 const item={updatedAt:1000,expiresAt:7000}
 assert.equal(lifetimeFraction(item,4000),.5)
 assert.equal(lifetimeFraction({...item},4100),2900/6000)
 const updated={updatedAt:4100,expiresAt:8100}
 assert.equal(lifetimeFraction(updated,4100),1)
})
