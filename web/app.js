'use strict';
const $=id=>document.getElementById(id);
const strings={
 en:{settings:'Settings',local:'On-device translation',scope:'Translate on copy',discord:'Discord desktop only',all:'All apps',manual:'Off · manual only',mode:'Translation mode',game:'Game · CPU',normal:'Standard · GPU',quality:'Quality · GPU',guard:'Switch to Game mode automatically',done:'Done',paste:'Paste & translate',run:'Translate',result:'Translation',copy:'Copy translation',copied:'Copied',source:'Type or paste a message…',output:'Your translation will appear here',auto:'Detect language',en:'English',ja:'Japanese',both:'Japanese / English',loading:'Loading model…',failed:'Translation failed. Check the model or try Game mode.',long:'Up to 50,000 characters.',stop:'Stop',stopped:'Stopped. Partial result.',partial:'Incomplete. Check the last section.',manualLong:'Press Translate to start.',busy:'Translating…',title:{discord:'Translate copies from Discord',manual:'Manual translation',all:'Translate copies from all apps'},hint:'Copy to preview. Press KEY to copy the translation.',manualHint:'Copy text, then press KEY to translate it onto the clipboard.',shortcut:'KEY   ·   Translate to clipboard',scopeText:{discord:'Only new text copied while the Discord desktop app is active is previewed.',manual:'No automatic clipboard reading. The shortcut still works in any app.',all:'Text copied in any app may appear on screen, including private information.'},modeText:{game:'LFM2 350M · Two CPU threads. Keeps translation off the GPU.',normal:'LFM2 350M · Requests Vulkan on Windows or Metal on Mac.',quality:'TranslateGemma 4B · Single-message translation, higher memory use. Speed depends on your GPU.'},guardHint:'When a full-screen window is detected, use CPU translation for another 90 seconds after leaving it.',macHint:'Detects some Steam, Minecraft and Epic games by app location. Keeps CPU mode for another 90 seconds.',download:'Download 2.49 GB',terms:'Optional model by Google, quantized by mradermacher. Downloading from Hugging Face is subject to the Gemma terms at ai.google.dev/gemma/terms.',downloadError:'Download failed. Retry',keyError:'Shortcut unavailable. Use Paste & translate.',saveError:'Could not save settings.',empty:'No text to paste.',wipe:'Clear',flip:'Switch direction',ready:'Ready',failure:'Engine unavailable',guarded:'Game · Auto'},
 ja:{settings:'設定',local:'端末内で翻訳',scope:'コピー時の自動翻訳',discord:'Discord デスクトップ版のみ',all:'すべてのアプリ',manual:'オフ・手動のみ',mode:'翻訳モード',game:'ゲーム · CPU',normal:'標準 · GPU',quality:'高精度 · GPU',guard:'ゲームモードに自動で切り替える',done:'完了',paste:'貼り付けて翻訳',run:'翻訳する',result:'翻訳結果',copy:'訳文をコピー',copied:'コピー済み',source:'文章を入力、または貼り付け…',output:'ここに訳文が表示されます',auto:'言語を自動判定',en:'英語',ja:'日本語',both:'日本語 / 英語',loading:'モデルを準備中…',failed:'翻訳できません。モデルを確認するかゲームモードをお試しください。',long:'上限は50,000文字です。',stop:'中止',stopped:'中止しました。途中までの訳です。',partial:'途中で翻訳が止まりました。',manualLong:'翻訳ボタンで開始します。',busy:'翻訳中…',title:{discord:'Discord でコピーしたら翻訳',manual:'手動で翻訳',all:'すべてのアプリでコピーしたら翻訳'},hint:'コピーで訳文を表示。KEY で訳文をコピー。',manualHint:'原文をコピーして KEY で訳文に置き換え。',shortcut:'KEY   ·   訳文に置き換え',scopeText:{discord:'Discord デスクトップ版が最前面のときにコピーした文章だけを表示します。',manual:'クリップボードの自動読み取りを停止します。ショートカットはどのアプリでも使えます。',all:'ほかのアプリでコピーした個人情報なども画面に表示される可能性があります。'},modeText:{game:'LFM2 350M · CPU 2スレッドで翻訳。推論にはGPUを使いません。',normal:'LFM2 350M · Windows は Vulkan、Mac は Metal を優先します。',quality:'TranslateGemma 4B · メモリ消費が増えます。翻訳速度は GPU によって変わります。'},guardHint:'全画面のウィンドウを検出すると、解除後90秒までCPUで翻訳します。',macHint:'一部の Steam、Minecraft、Epic のゲームをアプリの場所から判定します。切り替え後90秒間はCPUを使います。',download:'2.49 GB をダウンロード',terms:'Google のモデルを mradermacher が量子化したものです。Hugging Face から取得します。Gemma 利用規約は ai.google.dev/gemma/terms をご確認ください。',downloadError:'取得に失敗。再試行',keyError:'ショートカットを登録できません。貼り付けて翻訳をご利用ください。',saveError:'設定を保存できませんでした。',empty:'貼り付ける文章がありません。',wipe:'クリア',flip:'翻訳方向を切り替え',ready:'準備完了',failure:'起動失敗',guarded:'ゲーム · 自動'}
};
let api,documentId=0,webgpu=false,gpuLoad='';
const countText=s=>Array.from(s).length;
const isLong=()=>countText($('source').value)>600;
function endDocument(){
 documentId=0;$('progress').hidden=true;$('stop').hidden=true;
 $('output').setAttribute('aria-live','polite');
}
let p,t,key,mac,hasQuality,hasContext,historySize=0,downloadingMode="",guarded,engine='loading',status='',direction='',isBusy=false,progress=0,prevWatch='double',timer,typing;
const opts=(id,values,sel)=>$(id).replaceChildren(...values.map(x=>new Option(t[x],x,x===sel,x===sel)));
const usesContext=m=>m==='context'||m==='contextcpu';
const missing=m=>usesContext(m)?!hasContext:m==='quality'&&!hasQuality;
function state(){
 $('contextControls').hidden=!usesContext(p.Mode)||guarded;
 $('historyToggle').setAttribute('aria-checked',String(p.UseHistory));
 $('historyToggle').title=p.UseHistory?t.historyOn:t.historyOff;
 $('reset').hidden=!p.UseHistory;
 $('reset').textContent=historySize+(p.Lang==='ja'?'/5  ·  リセット':'/5  ·  Reset');
 $('reset').title=p.Lang==='ja'?'チャンネルを変えたらリセットしてください':'Reset when switching channels';
 $('engine').textContent=engine==='failed'?t.failure:engine==='loading'?(gpuLoad?'WebGPU · '+gpuLoad:t.loading):guarded?t.guarded:t[engine]||t[p.Mode];
 $('engine').parentElement.className='status '+(engine==='loading'?'wait':engine==='failed'?'error':'');
 $('target').textContent=t[direction||($('direction').value==='auto'?'both':$('direction').value)];
 const size=countText($('source').value);
 $('count').textContent=size.toLocaleString('en-US')+' / 50,000';
 $('count').classList.toggle('over',size>50000);
 $('run').disabled=isBusy||size>50000||!$('source').value.trim();
 $('flip').disabled=!!documentId;
 $('copyButton').disabled=!$('output').textContent||isBusy;
 $('output').dataset.placeholder=isBusy?t.busy:t.output;
 $('note').textContent=size>50000?t.long:t[status]||(!isBusy&&size>600&&!$('output').textContent?t.manualLong:'');
}
function render(){
 t=strings[p.Lang];
 const jp=p.Lang==='ja', chord=mac?'⌘ + C + C':'Ctrl + C + C';
 t.blocked=jp?'Windows が llama-server.exe を拒否しました。保護の履歴を確認してください。':'Windows denied llama-server.exe. Check Protection history.';
 t.startup=jp?'エンジンを起動できません。保護の履歴と展開先を確認し、30秒後に再試行してください。':'Engine unavailable. Check Protection history and extracted files. Retry after 30 s.';
 t.context=jp?'文脈翻訳 · GPU':'Context · GPU';
 t.contextcpu=jp?'文脈翻訳 · CPU':'Context · CPU';
 if(webgpu){
  t.normal=jp?'標準 · WebGPU':'Standard · WebGPU';
  t.context=jp?'文脈翻訳 · WebGPU':'Context · WebGPU';
  t.quality=jp?'高精度 · WebGPU':'Quality · WebGPU';
  t.fallback=jp?'GPU利用不可 · CPUで翻訳':'GPU unavailable · Using CPU';
  t.modeText.normal=jp?'同梱モデルでGPU翻訳。使えない場合は自動でCPUに切り替えます。':'Use WebGPU with the included model. Falls back to CPU if unavailable.';
  t.modeText.quality=jp?'TranslateGemma 4B。約2.5 GBの一時領域が必要です。':'TranslateGemma 4B. Needs about 2.5 GB of temporary space.';
 }
 t.useHistory=jp?'会話を考慮':'Use chat context';
 t.historyOn=jp?'直近5件までの原文を参照。5分で消去します。チャンネルを変えたらリセットしてください。オフにすると履歴は消えます。':'Uses up to 5 originals in RAM for 5 minutes. Reset when switching channels. Turning this off clears history.';
 t.historyOff=jp?'今の文章だけを翻訳します。会話履歴を消去し、新しい履歴も残しません。':'Translates only the current message. Clears chat history and stops saving new messages.';
 $('useHistory').checked=p.UseHistory;
 $('storm').checked=!!p.Stormworks;
 Object.assign(t,jp?{storm:'Stormworks 用語辞書',browse:'辞書を見る',dictHint:'地名の読みと日本語名は訳例です。英語名または日本語名を押すとコピーできます。',anyKind:'すべて',term:'用語・略語',map:'地名',part:'パーツ',slang:'プレイヤー表現'}:{storm:'Stormworks glossary',browse:'Browse',dictHint:'Japanese names and readings are suggestions. Click a term to copy it.',anyKind:'All categories',term:'Terms & acronyms',map:'Map locations',part:'Components',slang:'Player phrases'});
 t.double=jp?'2回コピーで翻訳（全アプリ）':'Copy twice · All apps';
 t.title.double=jp?chord+' で翻訳':chord+'   ·   Translate selection';
 t.scopeText.double=jp?'同じアプリで約1秒以内に2回コピーすると、2回目の文章を翻訳します。':'Two copies in the same app within a second translate the second selection.';
 t.expand=jp?'小窓の代わりにメイン画面を開く':'Open the main window instead of a preview';
 t.discord=jp?'1回で翻訳（Discord デスクトップ版）':'Copy once · Discord desktop only';
 t.all=jp?'1回で翻訳（全アプリ）':'Copy once · All apps';
 document.documentElement.lang=p.Lang;
 document.querySelectorAll('[data-i]').forEach(x=>x.textContent=t[x.dataset.i]);
 $('lang').textContent=p.Lang==='en'?'日本語':'English';
 for(const id of ['settings','wipe','flip','close']) $(id).title=t[id]||t.done;
 $('source').placeholder=t.source;
 $('shortcut').textContent=t.shortcut.replace('KEY',key);
 $('copyLabel').textContent=t.copy;
 $('toggle').setAttribute('aria-checked',p.Watch!=='manual');
 document.querySelector('.quick').classList.toggle('off',p.Watch==='manual');
 $('watchTitle').textContent=t.title[p.Watch];
 $('hint').textContent=p.Watch==='double'?(jp?(mac?'⌘':'Ctrl')+' を押したまま C を2回。'+(p.Expand?'メイン画面に訳文を表示します。':'小窓の「コピー」で訳文を貼り付けられます。'):'Hold '+(mac?'⌘':'Ctrl')+' and tap C twice. '+(p.Expand?'See the result in this window.':'Click Copy in the preview to use the translation.')):(p.Watch==='manual'?t.manualHint:t.hint).replace('KEY',key);
 opts('direction',['auto','en','ja'],$('direction').value||'auto');
 $('direction').options[1].text=t.ja;$('direction').options[2].text=t.en;
 $('expand').checked=!!p.Expand;opts('watch',['double','discord','all','manual'],p.Watch);opts('mode',['game','normal','quality','context','contextcpu'],p.Mode);
 $('guard').checked=p.Guard;$('guardHint').textContent=mac?t.macHint:t.guardHint;
 describe();state();
}
function describe(){
 $('openMode').hidden=$('watch').value!=='double';
 $('scopeText').textContent=t.scopeText[$('watch').value];
 const mode=$('mode').value;
 $('historyRow').hidden=!usesContext(mode);
 const device=mode==='contextcpu'?(p.Lang==='ja'?'CPU 2スレッド':'2 CPU threads'):(webgpu?'WebGPU':'GPU');
 $('modeText').textContent=usesContext(mode)?'Qwen3 4B · '+device+' · '+($('useHistory').checked?t.historyOn:t.historyOff):t.modeText[mode];
 if(webgpu && mode==='context') $('modeText').textContent+=p.Lang==='ja'?' 約2.5 GBの一時領域を使います。':' Needs about 2.5 GB of temporary space.';
 $('downloadArea').hidden=!missing(mode);
 $('modelTerms').textContent=usesContext(mode)?(p.Lang==='ja'?'Qwen3-4B-Instruct-2507（Unsloth Q4_K_M）を Hugging Face から取得します。':'Download Qwen3-4B-Instruct-2507 (Unsloth Q4_K_M) from Hugging Face.'):t.terms;
 $('mode').disabled=progress>0;
 $('done').disabled=missing(mode);
 $('guardHint').textContent=(mac?t.macHint:t.guardHint)+(usesContext(mode)&&$('useHistory').checked&&$('guard').checked?(p.Lang==='ja'?' ゲーム検出時は文脈を消去し軽量モデルに切り替えます。':' Game detection clears context and switches to the small model.'):'');
 $('download').disabled=progress>0;
 $('download').textContent=progress<0?t.downloadError:progress>0?progress+'%':usesContext(mode)?t.download.replace('2.49','2.50'):t.download;
}
async function save(changes){
 const next={...p,...changes};
 const changed=next.UseHistory!==p.UseHistory;
 try{
  await api.Save(next);p=next;
  if(changed){historySize=0;isBusy=false;clearResult()}
  const info=await api.State();guarded=info.guarded;historySize=info.messages||0;
  if(status==='saveError')status='';
 }catch{status='saveError'}
 render()
}
function clearResult(){clearTimeout(typing);endDocument();
 clearTimeout(timer);direction='';status='';$('output').textContent='';$('time').textContent='';$('copyLabel').textContent=t.copy;state();
}
function run(draft=false){clearTimeout(typing);if(countText($('source').value)>50000 || (draft===true&&isLong())){state();return}if($('source').value.trim()){
 const args=[$('source').value,$('direction').value];
 if(draft===true)api.Draft(...args);else api.Translate(...args);
}}
function copied(){$('copyLabel').textContent=t.copied;clearTimeout(timer);timer=setTimeout(()=>$('copyLabel').textContent=t.copy,1700)}
async function init(){
 api=window.go.main.App;const info=await api.State();p=info.prefs;mac=info.os==='darwin';key=mac?'⌘ ⇧ E':'Ctrl + Shift + E';guarded=info.guarded;hasQuality=info.quality;hasContext=info.context;historySize=info.messages||0;
 webgpu=!!info.webgpu;
 engine=info.engine||'loading';if(info.keyerror)status='keyError';render();
 const on=window.runtime.EventsOn;
 if(webgpu) {
  try { (await import('./gpu.js')).attachGPU(on,api,v=>{gpuLoad=v;state()}); }
  catch { on('gpu-run',task=>api.GPUReply(task.id,'')); }
 }
 on('engine',v=>{engine=v;state()});on('guard',v=>{guarded=v;state()});on('idle',()=>{if(documentId){endDocument();status='stopped';$('time').textContent=''}isBusy=false;state()});
 on('empty',()=>{status='empty';state()});on('keyerror',()=>{status='keyError';state()});on('copied',copied);
 on('progress',v=>{
  if(!documentId||v.ID!==documentId)return;
  $('progress').max=v.Total||1;$('progress').value=v.Done;
  $('time').textContent=v.Done+' / '+v.Total;
  if(v.Text)$('output').textContent=v.Text;
 });
 on('result',r=>{
  if(r.Document&&!r.Busy&&!r.Error&&r.ID!==documentId)return;
  endDocument();
  if(r.Document&&r.Busy){
   documentId=r.ID;$('progress').removeAttribute('value');
   $('stop').hidden=false;$('progress').hidden=false;
   $('output').setAttribute('aria-live','off');
  }
  clearTimeout(typing);isBusy=r.Busy;status=r.Error;if($('direction').value!=='auto'&&$('direction').value!==r.Direction)$('direction').value='auto';direction=r.Direction;
  if($('source').value!==r.Source)$('source').value=r.Source;$('output').textContent=r.Text;$('copyLabel').textContent=t.copy;
  $('time').textContent=r.Text?r.Millis+' ms':'';
  if(r.Copied)copied();state();
 });
 on('history',n=>{historySize=n;state()});
 on('download',v=>{progress=v;if(v===101){if(usesContext(downloadingMode))hasContext=true;else hasQuality=true;progress=0}describe()});
 $('historyToggle').onclick=async()=>{
  $('historyToggle').disabled=true;
  try{await save({UseHistory:!p.UseHistory})}finally{$('historyToggle').disabled=false}
 };
 $('reset').onclick=async()=>{clearTimeout(typing);await api.ResetContext();historySize=0;isBusy=false;$('source').value='';clearResult()};
 $('settings').onclick=()=>{render();if(progress>0){$('mode').value=downloadingMode;describe()}$('panel').showModal()};
 let vocabulary;
 const norm=s=>s.normalize('NFKC').toLowerCase().replace(/[\s・’'_-]/g,'').replace(/[ぁ-ゖ]/g,c=>String.fromCharCode(c.charCodeAt(0)+96));
 function lookup(){
  const q=norm($('query').value),group=$('kind').value;
  const results=vocabulary.filter(x=>(group==='anyKind'||x.group===group)&&x.search.includes(q));
  $('matchCount').textContent=results.length.toLocaleString('en-US')+' / '+vocabulary.length.toLocaleString('en-US');
  $('copyTerm').textContent='';
  const list=$('terms');list.replaceChildren();list.scrollTop=0;
  const frag=document.createDocumentFragment();
  for(const {group,en,ja} of results){
   const row=document.createElement('div');
   for(const values of [en,ja]){
    const button=document.createElement('button');button.textContent=values[0];
    button.onclick=async()=>{$('copyTerm').textContent=await api.Copy(values[0])?t.copied:''};row.append(button)
   }
   const aliases=en.slice(1).concat(ja.slice(1));
   const desc=document.createElement('small');desc.textContent=[t[group],...aliases].join('  ·  ');row.append(desc);
   frag.append(row);
  }
  list.append(frag)
 }
 $('browse').onclick=async()=>{
  if(!vocabulary)vocabulary=(await api.StormDictionary()).trim().split('\n').map(line=>{
   const [group,a,b]=line.split('\t');return {group,en:a.split('|'),ja:b.split('|'),search:norm(a+'|'+b)}
  });
  $('query').placeholder=p.Lang==='ja'?'ハリソン、MC、Physics Sensor…':'Harrison, MC, 物理センサー…';
  $('query').value='';opts('kind',['anyKind','map','part','term','slang'],'anyKind');
  lookup();$('dictionary').showModal();$('query').focus();
 };
 $('query').oninput=$('kind').onchange=lookup;
 $('closeDict').onclick=()=>$('dictionary').close();
 $('close').onclick=()=>$('panel').close();
 $('useHistory').onchange=$('guard').onchange=$('watch').onchange=$('mode').onchange=describe;
 $('download').onclick=()=>{downloadingMode=$('mode').value;progress=1;describe();api.Download(downloadingMode)};
 $('done').onclick=async()=>{
  if(missing($('mode').value)){ $('download').focus();return }
  await save({Watch:$('watch').value,Mode:$('mode').value,Guard:$('guard').checked,Stormworks:$('storm').checked,UseHistory:$('useHistory').checked,Expand:$('expand').checked});$('panel').close();
 };
 $('lang').onclick=()=>save({Lang:p.Lang==='en'?'ja':'en'});
 $('toggle').onclick=()=>{if(p.Watch!=='manual')prevWatch=p.Watch;save({Watch:p.Watch==='manual'?prevWatch:'manual'})};
 $('stop').onclick=()=>{
  if(!documentId)return;
  endDocument();isBusy=false;status='stopped';$('time').textContent='';state();api.Clear();
 };
 $('run').onclick=run;
 $('pasteButton').onclick=()=>{clearTimeout(typing); $('direction').value='auto';api.Paste()};
 $('copyButton').onclick=async()=>{if(await api.Copy($('output').textContent))copied()};
 $('wipe').onclick=()=>{api.Clear();isBusy=false;$('source').value='';clearResult();$('source').focus()};
 $('source').oninput=ev=>{if(isBusy){isBusy=false;api.Clear()}clearResult();if(ev.inputType==='insertFromPaste')run();else if(!ev.isComposing&&!isLong())typing=setTimeout(()=>run(true),600)};
 $('source').oncompositionend=()=>{clearTimeout(typing);if(!isLong())typing=setTimeout(()=>run(true),600)};
 $('source').onkeydown=ev=>{if(ev.key==='Enter'&&!ev.shiftKey&&!ev.isComposing){ev.preventDefault();if(!documentId)run()}};
 $('direction').onchange=()=>{direction='';state();run()};
 $('flip').onclick=()=>{
  let v=direction||$('direction').value;
  if($('output').textContent)$('source').value=$('output').textContent;
  $('direction').value=v==='en'?'ja':'en';clearResult();run()
 };
}
if(window.go?.main?.App)init();else window.addEventListener('load',init,{once:true});
