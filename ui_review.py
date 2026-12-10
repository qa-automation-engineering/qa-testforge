import subprocess,time,re,json,io,zipfile,requests,os,socket,sys,base64
from pathlib import Path
from playwright.sync_api import sync_playwright
ROOT=Path(__file__).resolve().parent
exe=Path(os.environ.get('TESTFORGE_EXE',str(ROOT/'dist/testforge-linux-review')))
s=socket.socket();s.bind(('127.0.0.1',0));port=s.getsockname()[1];s.close()
base=f'http://127.0.0.1:{port}'
p=subprocess.Popen([str(exe),'serve','--addr',f'127.0.0.1:{port}'],stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
try:
  for i in range(100):
    try:
      q=requests.get(base,timeout=.2)
      if q.status_code==200:break
    except requests.RequestException:time.sleep(.03)
  else:raise RuntimeError('UI not listening')
  html=q.text
  with sync_playwright() as pw:
    browser=pw.chromium.launch(headless=True,executable_path=os.environ.get('CHROMIUM','/usr/bin/chromium'),args=['--no-sandbox'])
    for w,h in [(1920,1080),(1366,768),(390,844)]:
      page=browser.new_page(viewport={'width':w,'height':h},accept_downloads=True)
      failures=[]
      page.on('pageerror',lambda e:failures.append(str(e)))
      def forward(source,path,body='',headers=None):
        data=base64.b64decode(body) if body else b''
        response=requests.get(base+path,timeout=15) if path=='/demo-journey.json' else requests.post(base+path,data=data,headers=headers or {},timeout=15)
        return {'status':response.status_code,'data':base64.b64encode(response.content).decode(),'type':response.headers.get('Content-Type','application/octet-stream'),'disposition':response.headers.get('Content-Disposition','')}
      page.expose_binding('__qaBridge',forward)
      page.evaluate('''() => {
      window.fetch = async (path, options={}) => {
        let payload = options.body, headers = {...options.headers};
        if(payload instanceof FormData){
          const req=new Request('http://unit.test', {method:'POST',body:payload});
          payload=await req.arrayBuffer();headers['Content-Type']=req.headers.get('content-type');
        }
        if(typeof payload==='string')payload=new TextEncoder().encode(payload);
        if(!payload)payload=new Uint8Array();
        const bytes=new Uint8Array(payload);let binary='';for(let i=0;i<bytes.length;i++)binary+=String.fromCharCode(bytes[i]);
        const result=await window.__qaBridge(path,btoa(binary),headers);
        const raw=atob(result.data), output=new Uint8Array(raw.length);for(let i=0;i<raw.length;i++)output[i]=raw.charCodeAt(i);
        return new Response(output,{status:result.status,headers:{'Content-Type':result.type,'Content-Disposition':result.disposition}});
      };
      }''')
      page.set_content(html,wait_until='load')
      assert page.title().startswith('QA TestForge')
      page.locator('#open-demo').click()
      page.wait_for_function("document.querySelector('#count-operations').textContent.trim()==='3'",timeout=12000)
      page.locator('button[data-tab="cases"]').click()
      assert page.locator('#cases-body tr').count()==3
      assert int(page.locator('#suggestions-count').inner_text()) > 0
      assert page.locator('#suggestions-body tr').count()>0
      assert 'утверждённые или выполняемые тесты' in page.locator('#page-cases').inner_text()
      page.locator('button[data-tab="generate"]').click()
      page.locator('#preview-code').click()
      page.locator('#code-preview').wait_for(state='visible',timeout=12000)
      source=page.locator('#code-preview').inner_text()
      assert 'public class GeneratedApiContractTest' in source
      page.locator('button[data-tab="journey"]').click()
      page.locator('#journey-demo').click()
      page.wait_for_function("document.querySelector('#journey-input').value.includes('banking transfer')",timeout=12000)
      page.locator('#journey-check').click()
      page.wait_for_function("document.querySelector('#journey-status').textContent.includes('3 шагов')",timeout=12000)
      page.locator('#journey-preview').click()
      page.locator('#journey-code').wait_for(state='visible',timeout=12000)
      journey_source=page.locator('#journey-code').inner_text()
      assert 'public class GeneratedBusinessJourneyTest' in journey_source
      page.screenshot(path=str(ROOT/'dist'/f'ui-business-journey-{w}.png'),full_page=True)
      page.screenshot(path=str(ROOT/'dist'/f'ui-interaction-{w}.png'),full_page=True)
      doc_width=page.evaluate('document.documentElement.scrollWidth');view_width=page.evaluate('window.innerWidth')
      assert doc_width<=view_width+2,(w,doc_width,view_width)
      print('GUI_PASS',w,h,'rows',page.locator('#cases-body tr').count(),'code chars',len(source),'overflow',doc_width-view_width,'errors',failures)
      assert not failures,failures
      page.close()
    browser.close()
finally:
  p.terminate();p.wait(timeout=5)
