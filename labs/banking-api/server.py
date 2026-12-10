"""Local-only synthetic banking API for QA TestForge. No real money, accounts or credentials."""
import argparse
import json
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from threading import RLock

class State:
    def __init__(self):
        self.lock=RLock()
        self.balance={'alice':2000,'bob':1000}
        self.transfers={}
        self.sequence=0
        self.fault=False

class Handler(BaseHTTPRequestHandler):
    server_version='QA-TestForge-SyntheticBank/1.0'
    def log_message(self, *_): pass
    def reply(self,status,data=None):
        content=json.dumps(data).encode() if data is not None else b''
        self.send_response(status)
        self.send_header('Cache-Control','no-store')
        if data is not None:self.send_header('Content-Type','application/json')
        self.send_header('Content-Length',str(len(content)))
        self.end_headers();self.wfile.write(content)
    def authorized(self):
        if self.path=='/health':return True
        if self.headers.get('Authorization')!='Bearer synthetic-secret-for-local-test':
            self.reply(401,{'error':'Unauthorized'});return False
        return True
    def do_GET(self):
        if not self.authorized():return
        if self.path=='/health':self.reply(200,{'status':'UP'});return
        s=self.server.state
        with s.lock:
            if self.path.startswith('/balances/'):
                account=self.path.split('/')[-1]
                if account in s.balance:self.reply(200,{'account':account,'balance':s.balance[account]})
                else:self.reply(404,{'error':'Account unknown'})
            elif self.path.startswith('/transfers/'):
                tid=self.path.split('/')[-1]
                if tid in s.transfers:
                    body=dict(s.transfers[tid]);body['transferId']=tid
                    self.reply(200,body)
                else:self.reply(404,{'error':'Transfer unknown'})
            else:self.reply(404,{'error':'No such path'})
    def do_POST(self):
        if not self.authorized():return
        if self.path!='/transfers':self.reply(404,{'error':'No such path'});return
        try:
            n=int(self.headers.get('Content-Length','0'))
            if n>8192:raise ValueError('Body limit')
            body=json.loads(self.rfile.read(n))
            if body.get('sender')!='alice' or body.get('recipient')!='bob' or body.get('currency')!='RUB' or type(body.get('amount')) is not int or body['amount']<=0:raise ValueError('Invalid synthetic transfer')
        except Exception as e:self.reply(400,{'error':str(e)});return
        s=self.server.state
        with s.lock:
            if body['amount']>s.balance['alice']:self.reply(409,{'error':'Insufficient funds'});return
            s.sequence+=1;tid=f'tf-{s.sequence}'
            s.balance['alice']-=body['amount'];s.balance['bob']+=body['amount']
            s.transfers[tid]={**body,'status':'CONFIRMED'}
            reply={'transferId':tid,'currency':'RUB','status':'CONFIRMED'}
            if s.fault:reply['currency']='USD'
            self.reply(201,reply)
    def do_DELETE(self):
        if not self.authorized():return
        if not self.path.startswith('/transfers/'):self.reply(404,{'error':'No such path'});return
        tid=self.path.split('/')[-1];s=self.server.state
        with s.lock:
            item=s.transfers.pop(tid,None)
            if item is None:self.reply(404,{'error':'Unknown transfer'});return
            s.balance['alice']+=item['amount'];s.balance['bob']-=item['amount']
            self.reply(204)

if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--port',type=int,default=18383);p.add_argument('--fault',action='store_true');args=p.parse_args()
    server=ThreadingHTTPServer(('127.0.0.1',args.port),Handler);server.state=State();server.state.fault=args.fault
    print(f'QA TESTFORGE SYNTHETIC_BANK_READY {server.server_address}',flush=True)
    try:server.serve_forever()
    finally:server.server_close()
