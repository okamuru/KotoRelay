// All model bytes come from the app's embedded asset handler. The ticket is
// valid for one request and never identifies a file outside the model set.
export function attachGPU(on, api, report) {
  let job, resident, idle;
  const stageName='kotorelay-gpu-weights.tmp';
  const purge=async root=>{try{await root.removeEntry(stageName)}catch{}};
  async function release() {
    clearTimeout(idle);
    const old=resident;
    resident=null;
    if(old) await old.worker.exit().catch(()=>{});
  }
  function cancel(id) {
    if(job && (!id || job.id===id)) {
      job.controller.abort();
      job=null;
      report('');
    }
  }
  on('gpu-cancel',cancel);
  on('gpu-release',()=>{cancel();void release()});

  async function load(task,signal) {
    if(resident?.mode===task.mode && resident.ready) return resident.worker;
    await release();
    signal.throwIfAborted();
    const adapter=await navigator.gpu?.requestAdapter();
    if(!adapter || adapter.info?.isFallbackAdapter || adapter.isFallbackAdapter ||
       !adapter.features.has('shader-f16') || !WebAssembly.Suspending) throw Error('No compatible GPU');
    const {Wllama}=await import('./wllama.js');
    signal.throwIfAborted();
    let offloaded=false;
    function check(...args) {
      if(args.some(line=>typeof line==='string' && /offloaded [1-9]\d*\/\d+ layers to GPU/.test(line))) offloaded=true;
    }
    const worker=new Wllama({default:'./wllama.wasm'},{
      logger:{debug:check,log:check,warn:()=>{},error:()=>{}}
    });
    worker.setCompat(null); // Never download compatibility code from a CDN.
    const entry={worker,mode:task.mode,ready:false};
    resident=entry;
    let root,handle,sink;
    try {
      // File-backed weights avoid large JS allocations and blob read failures.
      root=await navigator.storage.getDirectory();
      await purge(root);
      const {usage,quota}=await navigator.storage.estimate();
      if(quota-usage<task.size+67108864) throw Error('Insufficient temporary space');
      handle=await root.getFileHandle(stageName,{create:true});
      sink=await handle.createWritable();
      for(let offset=0;offset<task.size;offset+=task.chunk) {
        signal.throwIfAborted();
        const query=new URLSearchParams({ticket:task.id,mode:task.mode,offset});
        const res=await fetch('./gpu-weights?'+query,{cache:'no-store',signal});
        if(!res.ok) throw Error('Missing local weights');
        const buf=await res.arrayBuffer();
        if(buf.byteLength!==Math.min(task.chunk,task.size-offset)) throw Error('Truncated weights');
        await sink.write(buf);
        report(Math.floor((offset+buf.byteLength)*100/task.size)+'%');
      }
      await sink.close();
      sink=null;
      const model=await handle.getFile();
      signal.throwIfAborted();
      await worker.loadModel([model],{n_threads:1,n_parallel:1,n_gpu_layers:99,
        n_ctx:task.mode==='context'?4096:2048,n_batch:256,n_ubatch:64});
      signal.throwIfAborted();
      if(!offloaded) throw Error('No layers on GPU');
      entry.ready=true;
      return worker;
    } catch(e) {
      if(resident===entry) await release();
      throw e;
    } finally {
      if(sink) await sink.abort().catch(()=>{});
      if(root) await purge(root);
    }
  }
  async function run(task,current) {
    const signal=current.controller.signal;
    let value='';
    try {
      signal.throwIfAborted();
      const worker=await load(task,signal);
      report('');
      signal.throwIfAborted();
      const opts={...task.body,abortSignal:signal,stream:false};
      if(task.path==='/completion') {
        delete opts.n_predict;
        const item=(await worker.createCompletion(opts)).choices[0];
        if(!item.text?.trim()) throw Error('Empty completion');
        value=JSON.stringify({content:item.text,stop_type:item.finish_reason==='length'?'limit':'stop'});
      } else {
        const result=await worker.createChatCompletion(opts);
        if(!result.choices[0]?.message?.content?.trim()) throw Error('Empty translation');
        value=JSON.stringify({choices:result.choices});
      }
    } catch {
      if(!signal.aborted) await release();
    } finally {
      if(job===current) {
        job=null;
        report('');
        await api.GPUReply(task.id,value);
      }
      if(!job && resident) idle=setTimeout(()=>void release(),300000);
    }
  }
  let queue=Promise.resolve();
  on('gpu-run',task=>{
    clearTimeout(idle);
    cancel();
    const current={id:task.id,controller:new AbortController()};
    job=current;
    queue=queue.catch(()=>{}).then(()=>run(task,current));
  });
}
