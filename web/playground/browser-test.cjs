const assert=require('node:assert/strict'),fs=require('node:fs/promises'),http=require('node:http'),path=require('node:path');
const {chromium}=require('playwright');
async function main(){
 let base=process.argv[2],server;
 const revision=process.argv[3];
 if(!base.startsWith('https://')){
  const root=path.resolve(base),types={'.html':'text/html','.js':'text/javascript','.css':'text/css','.json':'application/json','.wasm':'application/wasm','.scala':'text/plain'};
  server=http.createServer(async(req,res)=>{const u=new URL(req.url,'http://localhost');const file=path.resolve(root,u.pathname==='/'?'index.html':u.pathname.slice(1));if(!file.startsWith(root+path.sep)||!types[path.extname(file)]){res.writeHead(404).end();return;}try{const b=await fs.readFile(file);res.writeHead(200,{'content-type':types[path.extname(file)]});res.end(b);}catch{res.writeHead(404).end();}});
  await new Promise(r=>server.listen(0,'127.0.0.1',r));base='http://127.0.0.1:'+server.address().port+'/';
 }
 const browser=await chromium.launch({headless:true});
 try{
  const page=await browser.newPage({viewport:{width:1280,height:720},acceptDownloads:true});const errs=[],reqs=[];
  page.on('pageerror',e=>errs.push(e.message));page.context().on('request',r=>reqs.push(r.url()));
  await page.goto(base);await page.waitForFunction(v=>document.body.dataset.revision===v,revision,{timeout:45000});
  const get=id=>page.locator('#'+id),want=async text=>{try{await page.waitForFunction(t=>document.getElementById('summary').innerText===t,text,{timeout:22000});}catch(error){console.error('Native state:',await get('status').innerText(),await get('diagnostics').innerText(),errs);throw error;}};
  await get('run').click();await want('Both agree');assert.match(await page.locator('[data-engine=reference]').innerText(),/720/);assert.match(await page.locator('[data-engine=machine]').innerText(),/720/);assert.match(await get('bytecode').innerText(),/fact/);
  await get('example').selectOption('contextual');await get('run').click();await want('Both agree');assert.match(await page.locator('[data-engine=machine]').innerText(),/33/);assert.notEqual(await get('givens').innerText(),'[]');
  await get('source').fill('def main(): Int = 44 + 2');await get('check').click();await want('Checked');assert.match(await get('results').innerText(),/without execution/);
  await get('run').click();await want('Both agree');assert.match(await page.locator('[data-engine=machine]').innerText(),/46/);
  const event=page.waitForEvent('download');await get('download').click();const artifact=await event;const p=JSON.parse(await fs.readFile(await artifact.path(),'utf8'));assert.equal(p.revision,revision);assert.equal(p.report.machine.value,'46');assert.equal(p.report.reference.value,'46');
  await get('source').fill('def main(): Int = "wrong"');await get('run').click();await want('Rejected');assert.match(await get('diagnostics').innerText(),/check failed/);
  await get('reset').click();await page.evaluate(()=>{document.getElementById('run').click();document.getElementById('stop').click();});assert.match(await get('status').innerText(),/Worker stopped/);assert.ok(await get('download').isDisabled());
  await get('example').selectOption('list');await get('run').click();await want('Both agree');assert.match(await page.locator('[data-engine=machine]').innerText(),/11/);
  await page.setViewportSize({width:390,height:844});await page.waitForFunction(()=>document.documentElement.scrollWidth<=innerWidth);
  assert.deepEqual(errs,[]);assert.ok(reqs.some(url=>url.endsWith('/fathom.wasm')));assert.ok(reqs.every(url=>url.startsWith(base)||url.startsWith('blob:')));
  console.log('Actual native Go WASM: factorial, givens, enum list, custom arithmetic, no-execute check, diagnostic, worker stop, native export and mobile.');
 }finally{await browser.close();if(server)await new Promise(r=>server.close(r));}
}
main().catch(e=>{console.error(e);process.exit(1);});
