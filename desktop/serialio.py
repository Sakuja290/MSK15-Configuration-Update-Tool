"""POSIX RS232 transport, with bounded I/O and strict frame acknowledgments."""
import os, glob, sys, termios, select, time, fcntl

def ports():
    patterns = ['/dev/cu.*'] if sys.platform == 'darwin' else ['/dev/ttyS*','/dev/ttyUSB*','/dev/ttyACM*','/dev/serial/by-id/*','/dev/ttyAMA*']
    return sorted({p for pattern in patterns for p in glob.glob(pattern) if 'Bluetooth' not in p})

class Port:
    def __init__(self,path):
        if not os.path.realpath(path).startswith('/dev/'): raise ValueError('Select a serial device under /dev')
        self.fd=os.open(path,os.O_RDWR|os.O_NOCTTY|os.O_NONBLOCK)
        if not os.isatty(self.fd):
            os.close(self.fd); raise ValueError('Not a serial tty device')
        try:
            if hasattr(termios,'TIOCEXCL'): fcntl.ioctl(self.fd,termios.TIOCEXCL)
            self.old=termios.tcgetattr(self.fd)
            a=termios.tcgetattr(self.fd)
            a[0]=0; a[1]=0; a[3]=0
            a[2]=termios.CS8|termios.CREAD|termios.CLOCAL
            a[4]=a[5]=termios.B57600
            a[6][termios.VMIN]=0; a[6][termios.VTIME]=0
            termios.tcsetattr(self.fd,termios.TCSANOW,a)
            termios.tcflush(self.fd,termios.TCIFLUSH)
        except BaseException:
            os.close(self.fd); raise
    def __enter__(self): return self
    def __exit__(self,*args):
        try: termios.tcsetattr(self.fd,termios.TCSANOW,self.old)
        finally:
            try:
                if hasattr(termios,'TIOCNXCL'): fcntl.ioctl(self.fd,termios.TIOCNXCL)
            finally: os.close(self.fd)
    def _io(self,n,writing=False):
        end=time.monotonic()+2; data=b''; sent=0
        while (sent<len(n) if writing else len(data)<n):
            left=end-time.monotonic()
            if left<=0: raise TimeoutError('Serial response timeout')
            r,w,_=select.select([] if writing else [self.fd],[self.fd] if writing else [],[],left)
            if not (w if writing else r): raise TimeoutError('Serial response timeout')
            try:
                if writing: sent+=os.write(self.fd,n[sent:])
                else:
                    chunk=os.read(self.fd,n-len(data))
                    if not chunk: raise OSError('Serial port disconnected')
                    data+=chunk
            except BlockingIOError: continue
        return data
    def transfer(self,raw,progress,log):
        records=raw.splitlines()
        if len(records)!=288 or any(len(r)!=24 for r in records): raise ValueError('Invalid record count or size')
        for i,line in enumerate(records,1):
            tx=b'\x02'+line+b'\x03'; self._io(tx,True);log.write(f'{i} TX {tx.hex()}\n');log.flush()
            rx=self._io(26);log.write(f'{i} RX {rx.hex()}\n');log.flush()
            if rx[0]!=6 or rx[2:23]!=tx[2:23]: raise OSError(f'Record {i}: invalid ACK')
            progress(i)
