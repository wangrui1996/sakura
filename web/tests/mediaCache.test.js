import test from 'node:test'
import assert from 'node:assert/strict'
import {createAudioCache} from '../src/utils/mediaCache.js'
test('同一音频并发下载合并，题间复用，超限淘汰，退出清理',async()=>{let calls=0;const cache=createAudioCache(async()=>{calls++;return new Blob(['1234'])},8,2);const [a,b]=await Promise.all([cache.get(1),cache.get(1)]);assert.equal(a,b);assert.equal(calls,1);await cache.get(2);await cache.get(1);await cache.get(3);await cache.get(2);assert.equal(calls,4);cache.dispose();await assert.rejects(cache.get(1),{name:'AbortError'})})
