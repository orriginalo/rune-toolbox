import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { parse, compileScript } from '../frontend/node_modules/@vue/compiler-sfc/dist/compiler-sfc.esm-browser.js';
import ts from '../frontend/node_modules/typescript/lib/typescript.js';
import { createRenderer, defineComponent, h, nextTick, ref } from '../frontend/node_modules/vue/index.mjs';

const dataModule = source => 'data:text/javascript;base64,' + Buffer.from(source).toString('base64');
const settle = async () => { for (let i = 0; i < 8; i++) { await Promise.resolve(); await nextTick(); } };

// Render the real compiled SFC with Vue's host renderer. An iframe node retains
// its identity/local draft only if the component never removes or replaces it.
test('catalog refresh and HUD toggles retain iframe; entry or role changes reload it', async () => {
  const calls = [];
  const fixture = {
    service: {
      GetView: async id => { calls.push(['widget', id]); return { url: 'http://widget/index.html' }; },
      GetFXView: async id => { calls.push(['fx', id]); return { url: 'http://fx/fx.html' }; },
    },
  };
  const saved = Object.fromEntries(['window', 'document', 'getComputedStyle', '__widgetFrameFixture'].map(k => [k, Object.getOwnPropertyDescriptor(globalThis, k)]));
  Object.assign(globalThis, {
    __widgetFrameFixture: fixture,
    window: { addEventListener() {}, removeEventListener() {} },
    document: { documentElement: {} },
    getComputedStyle: () => Object.assign([], { getPropertyValue: () => '' }),
  });
  const { descriptor } = parse(readFileSync(new URL('../frontend/src/overlay/WidgetFrame.vue', import.meta.url), 'utf8'));
  const compiled = compileScript(descriptor, { id: 'widget-frame-regression', inlineTemplate: true }).content;
  const imports = {
    vue: new URL('../frontend/node_modules/vue/index.mjs', import.meta.url).href,
    '@wailsio/runtime': dataModule('export const Events={On(){return()=>{}}}'),
    '../../bindings/changeme': dataModule('export const OverlayService=globalThis.__widgetFrameFixture.service;export const UpdateService={RegisterFrame:async()=>{},AckFrame:async()=>{}}'),
    '../components/ModalDialog.vue': dataModule('export default {render(){return null}}'),
  };
  const javascript = ts.transpileModule(compiled, { compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2022 } }).outputText
    .replace(/from ["']([^"']+)["']/g, (_, name) => {
      assert.ok(imports[name], 'unexpected component import: ' + name);
      return 'from ' + JSON.stringify(imports[name]);
    });
  let serial = 0;
  const renderer = createRenderer({
    createElement: tag => ({ tag, id: ++serial, children: [], props: {}, contentWindow: { postMessage() {} } }),
    createText: text => ({ text }), createComment: text => ({ text }),
    setText: (node, text) => { node.text = text; },
    setElementText: (node, text) => { node.text = text; },
    parentNode: node => node.parent,
    nextSibling: node => node.parent?.children[node.parent.children.indexOf(node) + 1],
    patchProp: (node, key, _old, value) => { node.props[key] = value; },
    insert(node, parent, anchor) {
      if (node.parent) this.remove(node);
      node.parent = parent;
      const index = anchor ? parent.children.indexOf(anchor) : -1;
      index < 0 ? parent.children.push(node) : parent.children.splice(index, 0, node);
    },
    remove(node) { const i = node.parent?.children.indexOf(node); if (i >= 0) node.parent.children.splice(i, 1); node.parent = null; },
  });
  const root = { children: [] };
  const manifest = ref({ id: 'notes', name: 'Notes', actions: [], overlay: { entry: 'overlay/index.html', fx: 'overlay/fx.html' } });
  const interactive = ref(true), pinned = ref(false), fx = ref(false);
  const Component = (await import(dataModule(javascript))).default;
  const app = renderer.createApp(defineComponent({ setup: () => () => h(Component, {
    module: manifest.value, mode: 'overlay', visible: interactive.value || pinned.value,
    interactive: interactive.value, pinned: pinned.value, fx: fx.value,
  }) }));
  const findFrame = node => node.tag === 'iframe' ? node : node.children?.map(findFrame).find(Boolean);
  try {
    app.mount(root); await settle();
    const original = findFrame(root); original.draft = 'unsaved text';
    assert.deepEqual(calls, [['widget', 'notes']]);
    for (const isPinned of [false, true]) {
      pinned.value = isPinned;
      for (let i = 0; i < 3; i++) {
        interactive.value = false; await settle();
        interactive.value = true;
        manifest.value = JSON.parse(JSON.stringify(manifest.value));
        await settle();
        assert.ok(findFrame(root) === original, 'refresh remounted the iframe');
        assert.equal(findFrame(root).draft, 'unsaved text');
        assert.equal(calls.length, 1, 'same entry re-requested after catalog refresh');
      }
    }
    manifest.value = { ...manifest.value, overlay: { ...manifest.value.overlay, entry: 'overlay/v2.html' } };
    await settle(); assert.equal(calls.length, 2); assert.ok(findFrame(root) !== original);
    fx.value = true; await settle();
    const effectFrame = findFrame(root);
    assert.deepEqual(calls.at(-1), ['fx', 'notes']);
    manifest.value = JSON.parse(JSON.stringify(manifest.value)); await settle();
    assert.ok(findFrame(root) === effectFrame); assert.equal(calls.length, 3);
    manifest.value = { ...manifest.value, overlay: { ...manifest.value.overlay, fx: 'overlay/next-fx.html' } };
    await settle(); assert.equal(calls.length, 4); assert.ok(findFrame(root) !== effectFrame);
  } finally {
    app.unmount();
    for (const [key, property] of Object.entries(saved)) property ? Object.defineProperty(globalThis, key, property) : delete globalThis[key];
  }
});
