import subprocess,time,re,json,io,zipfile,requests,os,socket,sys
from pathlib import Path
ROOT=Path(__file__).resolve().parent
exe=Path(os.environ.get('TESTFORGE_EXE',str(ROOT/'dist/testforge-linux-review')))
s=socket.socket();s.bind(('127.0.0.1',0));port=s.getsockname()[1];s.close()
base=f'http://127.0.0.1:{port}'
p=subprocess.Popen([str(exe),'serve','--addr',f'127.0.0.1:{port}'],stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
try:
    for i in range(75):
        try:
            r=requests.get(base,timeout=.2)
            if r.ok:break
        except requests.RequestException: time.sleep(.04)
    else: raise RuntimeError('UI not listening')
    token=re.search(r'__?SESSION_TOKEN__?',r.text)
    assert token is None,'unrendered token'
    tok=re.search(r'<meta name="testforge-token" content="([^"]+)"',r.text)
    assert tok, 'session token not found in HTML'
    token=tok.group(1)
    assert len(token)>25
    print('GET UI 200, token present')
    # Host spoof should not disclose the token
    x=requests.get(base,headers={'Host':'test-external.invalid'},timeout=2)
    assert x.status_code==403 and token not in x.text,(x.status_code,x.text[:100])
    print('HOST_REBIND 403')
    post=lambda path,data=None, headers=None,files=None: requests.post(base+path,json=data if files is None else None,files=files,headers={"X-TestForge-Token":token,**(headers or {})},timeout=30)
    assert requests.post(base+'/api/demo').status_code==403
    assert post('/api/demo',headers={'Origin':'https://evil.invalid'}).status_code==403
    assert post('/api/demo',headers={'Sec-Fetch-Site':'cross-site'}).status_code==403
    print('CSRF_ORIGIN_FETCH blocked')
    r=post('/api/demo');assert r.status_code==200,r.text
    plan=r.json();print('DEMO counts',plan['counts'])
    assert plan['counts']['READY_TO_GENERATE']==2
    assert plan.get('suggestions'), 'review-only suggestions not emitted'
    assert all(x['status'] in ('NEEDS_ORACLE','UNSAFE_TO_RUN') for x in plan['suggestions']), plan['suggestions']
    assert any(x['intent']=='workflow' for x in plan['suggestions'])
    print('REVIEW_IDEAS',len(plan['suggestions']),'non-executable')
    r=post('/api/preview',{'framework':'junit5','package':'engineering.qa.generated'})
    assert r.status_code==200,r.text
    assert 'statusCode(200)' in r.json()['source']
    r=post('/api/export',{'framework':'testng','package':'engineering.qa.generated'})
    assert r.status_code==200,r.text
    z=zipfile.ZipFile(io.BytesIO(r.content));names=z.namelist();assert len(names)>=5 and any(n.endswith('.java') for n in names)
    print('ZIP export',len(names),'files',len(r.content),'bytes')
    # Local-only runner refusal without confirmation / external host
    assert post('/api/run',{'confirm':False,'target':'http://127.0.0.1:38383','framework':'junit5'}).status_code==403
    assert post('/api/run',{'confirm':True,'target':'https://example.com','framework':'junit5'}).status_code==403
    print('RUN_TARGET guarded')
    # Approved stateful workflow: validate, source preview and export. All are offline-only.
    recipe=(ROOT/'fixtures/journeys/banking-transfer-approved.json').read_text(encoding='utf-8')
    body={'content':recipe,'framework':'junit5','package':'engineering.qa.generated'}
    jr=post('/api/journey/validate',body);assert jr.status_code==200,jr.text
    info=jr.json();assert info['steps']==3 and info['cleanup']==1 and info['mutations']
    jr=post('/api/journey/preview',body);assert jr.status_code==200,jr.text
    assert 'public class GeneratedBusinessJourneyTest' in jr.json()['source']
    jr=post('/api/journey/export',body);assert jr.status_code==200
    z=zipfile.ZipFile(io.BytesIO(jr.content));assert any(n.endswith('GeneratedBusinessJourneyTest.java') for n in z.namelist())
    bad=post('/api/journey/validate',{'content':'{"schema_version":"1","unexpected_script":"evil"}'})
    assert bad.status_code==422,bad.text
    print('JOURNEY validate+preview+export+bad-input blocked')

    # unsupported & missing input import - no ready test code leakage
    fixture=(ROOT/'fixtures/openapi-3.1.yaml').read_bytes()
    r=post('/api/import',files={'file':('api.yaml',fixture,'application/x-yaml')});assert r.status_code==200,r.text
    assert r.json()['counts']['NEEDS_DATA']==1
    r=post('/api/options',{'values':{'path.accountId':'test-002'}})
    assert r.status_code==200,r.text
    assert r.json()['counts']['READY_TO_GENERATE']==2
    print('IMPORT+OPTIONS readiness recalculated')
    # Playwright direct browser smoke may be disallowed by runner's sandbox.
    try:
       from playwright.sync_api import sync_playwright
       with sync_playwright() as pw:
          browser=pw.chromium.launch(headless=True,executable_path="/usr/bin/chromium",args=["--no-sandbox"])
          page=browser.new_page(viewport={'width':1366,'height':768})
          page.goto(base,wait_until='domcontentloaded',timeout=8000)
          page.wait_for_timeout(250)
          assert page.title().startswith('QA TestForge')
          page.screenshot(path=str(ROOT/'dist/ui-browser-review.png'),full_page=True)
          print('CHROMIUM UI native HTTP smoke PASS',page.title())
          browser.close()
    except Exception as e:
       print('CHROMIUM native HTTP smoke not confirmed:',type(e).__name__,str(e)[:280])
finally:
   p.terminate()
   try:p.wait(timeout=5)
   except:p.kill()
