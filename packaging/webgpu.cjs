const {copyFileSync}=require('node:fs');
const {dirname,join}=require('node:path');
const root=dirname(require.resolve('@wllama/wllama'));
for (const [src,to] of [['index.js','wllama.js'],['wasm/wllama.wasm','wllama.wasm']]) {
  copyFileSync(join(root,src),join(__dirname,'../web',to));
}
