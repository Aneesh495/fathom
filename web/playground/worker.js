/* One disposable Go/WASM runtime per manual action. No dynamic imports from user text. */
importScripts('./wasm_exec.js');
(async()=>{
  try {
    const go=new Go();
    const response=await fetch('./fathom.wasm');
    if(!response.ok)throw new Error('Native WASM unavailable');
    const {instance}=await WebAssembly.instantiate(await response.arrayBuffer(),go.importObject);
    const running=go.run(instance);
    if(typeof self.fathomAnalyze!=='function')throw new Error('Native entrypoint unavailable');
    self.onmessage=event=>{
      try{
        const result=JSON.parse(self.fathomAnalyze(event.data.source,event.data.execute));
        self.postMessage({type:'result',result});
      }catch(e){self.postMessage({type:'error',message:String(e)});}
    };
    running.catch(e=>self.postMessage({type:'error',message:String(e)}));
    self.postMessage({type:'ready'});
  }catch(e){self.postMessage({type:'error',message:String(e)});}
})();
