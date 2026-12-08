import base64, hashlib, io, os, pty, threading, unittest
from app import call
from serialio import Port

class DesktopTests(unittest.TestCase):
    def profile(self):
        d=call('blank'); self.assertEqual(len(d['slots']),32)
        self.assertTrue(all(t['Empty'] for t in d['slots']))
        return call('profile',Draft=d['draft'],Label='SAKUJA290 TEST')
    def test_roundtrip(self):
        d=self.profile();self.assertEqual(d['slots'][0]['Freq'],'11244')
        out=call('export',Draft=d['draft']);raw=base64.b64decode(out['raw']);self.assertEqual(len(raw),7488)
        self.assertEqual(hashlib.sha256(raw).hexdigest(),'32c9217e9aafdcd86caad1964cc3ee9954e3f29c20c16760a7ab8d0a2e19fb20')
        self.assertEqual(call('open',Raw=out['raw'])['draft'],d['draft'])
        clone=call('clone',Draft=d['draft'],Slot=31,Template=0);self.assertEqual(clone['slots'][31],clone['slots'][0])
        cleared=call('clear',Draft=clone['draft'],Slot=31);self.assertTrue(cleared['slots'][31]['Empty'])
        with self.assertRaises(ValueError):call('program',Draft=call('blank')['draft'])
        with self.assertRaises(ValueError):call('edit',Draft=d['draft'],Slot=-1,TP=d['slots'][0])
        with self.assertRaises(ValueError):call('open',Raw=base64.b64encode(b'invalid').decode())
    def simulated(self,bad=False):
        raw=base64.b64decode(call('program',Draft=self.profile()['draft'])['raw'])
        master,slave=pty.openpty();path=os.ttyname(slave);errors=[];progress=[]
        def echo():
            try:
                for i in range(288):
                    buf=b''
                    while len(buf)<26:buf+=os.read(master,26-len(buf))
                    assert buf[0]==2 and buf[-1]==3
                    reply=bytes([0x15 if bad and i==2 else 6])+buf[1:]
                    os.write(master,reply[:5]);os.write(master,reply[5:])
                    if bad and i==2:return
            except Exception as e:errors.append(e)
        try:
            with Port(path) as port:
                t=threading.Thread(target=echo,daemon=True);t.start()
                if bad:
                    with self.assertRaises(OSError):port.transfer(raw,progress.append,io.StringIO())
                    self.assertEqual(progress,[1,2])
                else:
                    port.transfer(raw,progress.append,io.StringIO());self.assertEqual(progress,list(range(1,289)))
                t.join(3);self.assertFalse(t.is_alive());self.assertFalse(errors)
        finally:os.close(master);os.close(slave)
    def test_serial_success(self):self.simulated()
    def test_serial_reject(self):self.simulated(True)
    def test_serial_timeout(self):
        master,slave=pty.openpty()
        try:
            with Port(os.ttyname(slave)) as p:
                with self.assertRaises(TimeoutError):p._io(26)
        finally:os.close(master);os.close(slave)

if __name__=='__main__':unittest.main()
