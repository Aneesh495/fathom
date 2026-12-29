const el=id=>document.getElementById(id);
const node=(tag,value,cls)=>{const n=document.createElement(tag);n.textContent=String(value??'');if(cls)n.className=cls;return n;};
let examples={},revision,worker=null,timer=null,last=null,ready=false;
function status(message,error=false){el('status').textContent=message;el('status').classList.toggle('error',error);}
function buttons(busy){
 el('check').disabled=busy||!ready;el('run').disabled=busy||!ready;el('stop').disabled=!busy;el('reset').disabled=!ready;
}
function terminate(){if(worker){worker.terminate();worker=null;}clearTimeout(timer);timer=null;buttons(false);}
function clearReport(){last=null;el('download').disabled=true;el('results').replaceChildren(node('p','No current execution result.','muted'));el('diagnostics').textContent='No current diagnostics.';el('givens').textContent='No current resolution trace.';el('bytecode').textContent='Check a program to inspect lowering.';el('summary').textContent='Ready';}
function draw(report,source,execute){
 last={revision,source,execute,report};el('download').disabled=false;
 el('summary').textContent=report.status==='agree'?'Both agree':report.status==='checked'?'Checked':report.status==='execution-error'?'Execution not verified':'Rejected';
 el('diagnostics').textContent=[report.error,report.diagnostics].filter(Boolean).join('\n')||'No native diagnostics.';
 el('givens').textContent=JSON.stringify(report.givens,null,2);el('bytecode').textContent=report.bytecode||'No bytecode emitted.';
 const results=el('results');results.replaceChildren();
 if(report.reference&&report.machine){
  results.append(node('p',report.agree?'Reference and stack machine agree.':'Execution failed or the engines disagreed.','agreement'+(report.agree?'':' bad')));
  for(const [label,value,id] of [['Reference walker',report.reference,'reference'],['Bytecode machine',report.machine,'machine']]){
    const card=node('div','','result');card.dataset.engine=id;card.append(node('strong',label),node('pre',(value.error?'Error: '+value.error:'Value: '+value.value)+(value.output?'\nOutput:\n'+value.output:'')));results.append(card);
  }
 }else results.append(node('p',report.status==='checked'?'Type check and native lowering succeeded without execution.':'No successful native execution.','muted'));
 status(report.status==='agree'?'Native dual execution complete.':report.status==='checked'?'Native type check and bytecode complete.':report.error||'Native rejected this program.',!['agree','checked'].includes(report.status));
}
function launch(execute){
 const source=el('source').value;if(new TextEncoder().encode(source).length>8192||source.length===0){status('Enter 1–8192 UTF-8 bytes.',true);return;}
 terminate();clearReport();buttons(true);el('summary').textContent='Running';status('Starting isolated native Go runtime…');
 const current=new Worker('./worker.js');worker=current;
 const fail=(message)=>{if(worker!==current)return;terminate();el('summary').textContent='Stopped';status(message,true);};
 timer=setTimeout(()=>fail('Native worker initialization timed out. Try again.'),15000);
 current.onerror=event=>{event.preventDefault();fail('Native worker stopped: '+event.message);};
 current.onmessage=event=>{
   if(worker!==current)return;
   const msg=event.data;
   if(msg.type==='ready'){
     clearTimeout(timer);timer=setTimeout(()=>fail('Local execution time limit reached; worker terminated.'),4000);
     status(execute?'Running both native engines…':'Checking and lowering…');current.postMessage({source,execute});
   }else if(msg.type==='result'){terminate();draw(msg.result,source,execute);}
   else if(msg.type==='error')fail(msg.message);
 };
}
function choose(){terminate();clearReport();el('source').value=examples[el('example').value];status('Example loaded. Choose check or run.');}
async function start(){
 try{
  const meta=await fetch('./source.json');if(!meta.ok)throw new Error('Source revision unavailable');revision=(await meta.json()).revision;
  for(const name of ['fact','contextual','list']){const r=await fetch('./examples/'+name+'.scala');if(!r.ok)throw new Error('Missing example '+name);examples[name]=await r.text();}
  document.body.dataset.revision=revision;el('sourceRevision').textContent='Source '+revision.slice(0,12);ready=true;buttons(false);choose();
  el('example').onchange=choose;el('reset').onclick=choose;
  el('source').oninput=()=>{terminate();clearReport();status('Source changed. Check or run to recompute.');};
  el('check').onclick=()=>launch(false);el('run').onclick=()=>launch(true);
  el('stop').onclick=()=>{terminate();clearReport();status('Worker stopped. No result claimed.');};
  el('download').onclick=()=>{if(!last)return;const u=URL.createObjectURL(new Blob([JSON.stringify(last,null,2)+'\n'],{type:'application/json'}));const a=node('a','');a.href=u;a.download='fathom-native-report.json';document.body.append(a);a.click();a.remove();setTimeout(()=>URL.revokeObjectURL(u),1000);};
 }catch(e){status(e.message,true);}
}
start();
