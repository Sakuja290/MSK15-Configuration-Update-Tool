"""MSK 15 native desktop companion for Linux and macOS."""
import base64, json, os, pathlib, queue, subprocess, sys, tempfile, threading, tkinter as tk, webbrowser
from tkinter import ttk, filedialog, messagebox, font
from serialio import Port, ports

HOME=pathlib.Path.home()
CONFIG=(HOME/'Library'/'Application Support' if sys.platform=='darwin' else pathlib.Path(os.environ.get('XDG_CONFIG_HOME',HOME/'.config')))/'Sakuja290'/'MSK15'
HELPER=pathlib.Path(getattr(sys,'_MEIPASS',pathlib.Path(__file__).parent))/'msk15-core'
REPO='https://github.com/Sakuja290/MSK15-Configuration-Update-Tool/releases'
DEFAULT='GER4C+ SAKUJA290'

def call(action,**kw):
    p=subprocess.run([str(HELPER)],input=json.dumps(dict(Action=action,**kw)),capture_output=True,text=True,timeout=10,check=True)
    d=json.loads(p.stdout)
    if d.get('error'): raise ValueError(d['error'])
    return d

def snapshot(raw,original):
    base=CONFIG/'Backups';base.mkdir(parents=True,exist_ok=True,mode=0o700)
    path=pathlib.Path(tempfile.mkdtemp(prefix='transfer-',dir=base))
    for name,data in [('outgoing.hex',raw),('input.hex',original)]:
        if data:
            with os.fdopen(os.open(path/name,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600),'wb') as f:f.write(data)
    return path

class App:
    def __init__(self,root):
        self.root=root;self.de=True;self.state=None;self.active=0;self.busy=False;self.original=None;self.path=None;self.q=queue.Queue();self.rendering=False
        try:
            s=json.loads((CONFIG/'desktop.json').read_text());self.de=bool(s.get('de',True));self.savedport=s.get('port','')
        except (OSError,ValueError):self.savedport=''
        self.label=tk.StringVar(value=DEFAULT);self.port=tk.StringVar(value=self.savedport);self.fields={k:tk.StringVar() for k in ('Name','Band','Freq','Rate','FEC')};self.template=tk.StringVar();self.status=tk.StringVar();self.boot=tk.StringVar();self.preview=tk.StringVar();self.progress=tk.IntVar();self.controls=[];self.labels=[]
        root.title('MSK 15 Configuration & Update Tool – Sakuja290');root.geometry('1110x720');root.minsize(890,640);root.protocol('WM_DELETE_WINDOW',self.close)
        style=ttk.Style();self.bold=font.nametofont('TkDefaultFont').copy();self.bold.configure(weight='bold');style.configure('Primary.TButton',font=self.bold)
        body=ttk.Frame(root,padding=12);body.pack(fill='both',expand=True)
        ttk.Label(body,text='MSK 15 Configuration & Update Tool | v1.2.0 | Developed by Sakuja290').pack(anchor='w',pady=(0,8))
        top=ttk.Frame(body);top.pack(fill='x');self.button(top,'Open file…','Datei öffnen…',self.open,True);self.button(top,'Blank list','Blankoliste',self.blank,True);self.button(top,'Save HEX…','HEX speichern…',self.save,True);self.button(top,'Apply Custom Profile by Sakuja290…','Custom Profil by Sakuja290 anwenden…',self.profile,True);self.button(top,'GitHub releases','GitHub-Releases',lambda:webbrowser.open(REPO));self.lang=self.button(top,'Deutsch / German','English / Englisch',self.language)
        row=ttk.Frame(body);row.pack(fill='x',pady=8);self.caption(row,'List label (1–16 ASCII)','Listenname (1–16 ASCII)',side='left');entry=ttk.Entry(row,textvariable=self.label,width=22);entry.pack(side='left',padx=8);self.controls.append(entry);self.button(row,DEFAULT,DEFAULT,lambda:self.label.set(DEFAULT))
        self.count=ttk.Label(row);self.count.pack(side='left',padx=8)
        split=ttk.Panedwindow(body,orient='horizontal');split.pack(fill='both',expand=True);left=ttk.Frame(split);right=ttk.Frame(split,padding=(10,0));split.add(left,weight=3);split.add(right,weight=1)
        self.caption(left,'Transponders / slots (DVB-S)','Transponder / Speicherplätze (DVB-S)');treebox=ttk.Frame(left);treebox.pack(fill='both',expand=True);self.tree=ttk.Treeview(treebox,columns=('slot','name','band','freq','rate','fec'),show='headings',selectmode='browse',height=16)
        for col,heading,w in [('slot','#',38),('name','Name',155),('band','HL/HH/VL/VH',90),('freq','MHz',75),('rate','kSym/s',75),('fec','FEC',50)]: self.tree.heading(col,text=heading);self.tree.column(col,width=w,stretch=col=='name')
        scrollbar=ttk.Scrollbar(treebox,orient='vertical',command=self.tree.yview);self.tree.configure(yscrollcommand=scrollbar.set);self.tree.pack(side='left',fill='both',expand=True);scrollbar.pack(side='right',fill='y');self.tree.bind('<<TreeviewSelect>>',self.select)
        self.caption(left,'Live configuration preview','Live-Vorschau / Konfiguration');tk.Label(left,textvariable=self.preview,bg='#a5ce52',fg='#214c34',font=('TkFixedFont',12),justify='left',anchor='nw',height=5,padx=8,pady=5).pack(fill='x',pady=(4,0))
        tk.Label(right,textvariable=self.boot,bg='#a5ce52',fg='#214c34',font=('TkFixedFont',12),justify='left',anchor='nw',height=4,padx=8,pady=5).pack(fill='x');self.caption(right,'Edit selected slot','Gewählten Platz bearbeiten')
        for key,en,de,opts in [('Name','Display name','Anzeigename',None),('Band','Band','Ebene',['HL','HH','VL','VH']),('Freq','Frequency (MHz)','Frequenz (MHz)',None),('Rate','Symbol rate (kSym/s)','Symbolrate (kSym/s)',['9259','11852','20000','21600','22000','24444','27500','28000','30000']),('FEC','FEC','FEC',['2/3','3/4','5/6','7/8'])]:
            self.caption(right,en,de);w=ttk.Entry(right,textvariable=self.fields[key]) if opts is None else ttk.Combobox(right,textvariable=self.fields[key],values=opts,state='readonly');w.pack(fill='x',pady=(0,5));self.controls.append(w)
        r=ttk.Frame(right);r.pack(fill='x');self.button(r,'Apply','Übernehmen',self.apply,True);self.button(r,'Reset','Zurücksetzen',self.show_slot);self.combo=ttk.Combobox(right,textvariable=self.template,state='readonly');self.combo.pack(fill='x',pady=5);self.controls.append(self.combo);r=ttk.Frame(right);r.pack(fill='x');self.button(r,'Clone template','Vorlage kopieren',self.clone);self.button(r,'Clear slot','Platz leeren',self.clear)
        self.caption(body,'Serial transfer / 57600 8N1','Serielle Übertragung / 57600 8N1');r=ttk.Frame(body);r.pack(fill='x',pady=4);self.portbox=ttk.Combobox(r,textvariable=self.port,width=30);self.portbox.pack(side='left',padx=(0,6));self.controls.append(self.portbox);self.button(r,'Refresh ports','Ports aktualisieren',self.refresh_ports);self.button(r,'Test port','Port testen',self.test_port);self.button(r,'Program MSK 15…','MSK 15 programmieren…',self.program,True);self.button(r,'Logs','Protokolle',self.logs);ttk.Progressbar(body,maximum=288,variable=self.progress).pack(fill='x',pady=4);ttk.Label(body,textvariable=self.status,wraplength=1050).pack(anchor='w')
        self.label.trace_add('write',lambda *_:self.previews());[v.trace_add('write',lambda *_:self.previews()) for v in self.fields.values()];self.refresh_ports();self.language(False);self.install(call('blank'));self.root.after(100,self.poll)
    def tr(self,en,de):return de if self.de else en
    def caption(self,p,en,de,**pack):
        w=ttk.Label(p);w.pack(anchor='w',pady=(4,2),**pack);self.labels.append((w,en,de));return w
    def button(self,p,en,de,cmd,primary=False):
        w=ttk.Button(p,command=lambda:self.safe(cmd),style='Primary.TButton' if primary else 'TButton');w.pack(side='left',padx=(0,5),pady=2);self.labels.append((w,en,de));self.controls.append(w);return w
    def safe(self,fn):
        if self.busy:return
        try:fn()
        except Exception as e:messagebox.showerror('MSK 15',str(e),parent=self.root)
    def language(self,toggle=True):
        if toggle:self.de=not self.de
        for w,en,de in self.labels:w.configure(text=self.tr(en,de))
        self.previews()
        if self.state:self.redraw()
    def request(self,action,**kw):
        label=self.label.get()
        if not (1<=len(label)<=16 and label.isascii() and all(32<=ord(c)<=126 for c in label)):raise ValueError(self.tr('List name: 1–16 printable ASCII characters.','Listenname: 1–16 druckbare ASCII-Zeichen.'))
        data={'Draft':self.state['draft']} if self.state.get('draft') else {'Raw':self.state['raw']};return call(action,**data,Label=label,**kw)
    def install(self,state,active=0):
        self.state=state;self.active=active;self.label.set(state['label']);self.redraw();self.show_slot()
    def redraw(self):
        self.rendering=True
        try:
            self.tree.delete(*self.tree.get_children());templates=[]
            for i,t in enumerate(self.state['slots']):
                self.tree.insert('', 'end',iid=str(i),values=(f'{i+1:02}',self.tr('Empty','Frei') if t['Empty'] else t['Name'],t['Band'],t['Freq'],t['Rate'],t['FEC']));
                if not t['Empty'] and not t['Locked']:templates.append(f'{i+1:02} {t["Name"]}')
            self.tree.selection_set(str(self.active));self.tree.see(str(self.active));self.combo.configure(values=templates);self.template.set(templates[0] if templates else '')
        finally:self.rendering=False
    def select(self,_):
        if self.rendering or not self.tree.selection() or self.busy:return
        i=int(self.tree.selection()[0]);
        if i!=self.active:
            try:self.check_pending()
            except Exception:
                self.tree.selection_set(str(self.active));return
            self.active=i;self.tree.selection_set(str(i));self.show_slot()
    def show_slot(self):
        t=self.state['slots'][self.active]
        for k,v in self.fields.items():v.set(t[k])
        self.previews()
    def previews(self):
        self.boot.set(f'Kathrein MSK15\n(c)2003 VMSK1501\n{self.label.get()[:16]}\n'+self.tr('Battery','Batterie')+'     --%');self.count.configure(text=f'{len(self.label.get())}/16')
        t={k:v.get() for k,v in self.fields.items()};band=t['Band'];freq=t['Freq'];lo=9750 if band.endswith('L') else 10600
        ifreq=str(int(freq)-lo) if freq.isdecimal() and band in ('HL','HH','VL','VH') else '—'
        self.preview.set(f'{self.active+1:02} | {t["Name"] or "—"}\n{freq or "—"} MHz   {band}   DVB-S/QPSK\nSR {t["Rate"]} kSym/s   FEC {t["FEC"]}   IF {ifreq} MHz\n'+self.tr('Preview only – no RF measurement','Vorschau – keine Empfangsmessung'))
    def apply(self):self.install(self.request('edit',Slot=self.active,TP={k:v.get() for k,v in self.fields.items()}),self.active)
    def clear(self):
        if messagebox.askyesno('MSK 15',self.tr('Clear selected slot?','Gewählten Platz leeren?')):self.install(self.request('clear',Slot=self.active),self.active)
    def clone(self):
        if self.template.get() and messagebox.askyesno('MSK 15',self.tr('Clone template into empty slot? Hardware test required.','Vorlage in freien Platz kopieren? Hardwaretest erforderlich.')):self.install(self.request('clone',Slot=self.active,Template=int(self.template.get()[:2])-1),self.active)
    def blank(self):
        if messagebox.askyesno('MSK 15',self.tr('Replace current list?','Aktuelle Liste ersetzen?')):self.original=None;self.path=None;self.install(call('blank'))
    def profile(self):
        self.check_pending();result=self.request('profile');changes=[f'{i+1:02}: {b["Name"]} {a["Freq"]} → {b["Freq"]}' for i,(a,b) in enumerate(zip(self.state['slots'],result['slots'])) if a!=b]
        if not changes:self.status.set(self.tr('Profile already current.','Profil bereits aktuell.'));return
        if messagebox.askyesno('MSK 15',self.tr('Apply profile? No device write.','Profil anwenden? Keine Geräteübertragung.')+'\n'+'\n'.join(changes)):self.install(result,self.active)
    def open(self):
        if not messagebox.askyesno('MSK 15',self.tr('Replace current list?','Aktuelle Liste ersetzen?')):return
        p=filedialog.askopenfilename(filetypes=[('MSK 15','*.hex *.Hex *.HEX *.msk15draft'),('All files','*')]);
        if p:
            raw=pathlib.Path(p).read_bytes();d=call('open',Raw=base64.b64encode(raw).decode());self.original=raw if pathlib.Path(p).suffix.lower()=='.hex' else None;self.path=pathlib.Path(p);self.install(d);self.status.set(self.tr('Loaded: ','Geladen: ')+pathlib.Path(p).name)
    def check_pending(self):
        t=self.state['slots'][self.active];fields={k:v.get() for k,v in self.fields.items()}
        if any(fields[k]!=t[k] for k in fields):
            answer=messagebox.askyesnocancel('MSK 15',self.tr('Apply pending slot changes? No discards them.','Offene Platzänderungen übernehmen? Nein verwirft sie.'))
            if answer is None:raise ValueError(self.tr('Cancelled.','Abgebrochen.'))
            if answer:self.apply()
            else:self.show_slot()
    def save(self):
        self.check_pending();raw=base64.b64decode(self.request('export')['raw']);p=filedialog.asksaveasfilename(defaultextension='.hex',initialfile='MSK15_custom.hex',filetypes=[('MSK 15 HEX','*.hex')]);
        if not p:return
        path=pathlib.Path(p);stem=path.stem.lower()
        if path.suffix.lower()!='.hex' or stem.endswith(('.hex','.msk15draft')):raise ValueError(self.tr('Use one .hex extension.','Nur eine .hex-Endung verwenden.'))
        if self.path and (path.resolve()==self.path.resolve() or (path.exists() and self.path.exists() and path.samefile(self.path))):raise ValueError(self.tr('Choose a new file to protect the input.','Zum Schutz der Eingabedatei einen neuen Namen wählen.'))
        path.write_bytes(raw);self.status.set(self.tr('Saved: ','Gespeichert: ')+str(path))
    def refresh_ports(self):
        ps=ports();self.portbox.configure(values=ps)
        if not self.port.get() and ps:self.port.set(ps[0])
    def test_port(self):
        if not self.port.get():raise ValueError(self.tr('Select a serial port.','Seriellen Port auswählen.'))
        with Port(self.port.get()):pass
        self.status.set(self.tr('Port opened successfully. No data sent.','Port erfolgreich geöffnet. Keine Daten gesendet.'))
    def logs(self):
        p=CONFIG/'Backups';p.mkdir(parents=True,exist_ok=True);subprocess.Popen(['open' if sys.platform=='darwin' else 'xdg-open',str(p)])
    def program(self):
        self.check_pending();raw=base64.b64decode(self.request('program')['raw']);port=self.port.get()
        if not port:raise ValueError(self.tr('Select serial port.','Seriellen Port auswählen.'))
        if not messagebox.askyesno('MSK 15',self.tr('Unix serial transfer is not hardware-tested. Keep a working HEX and recovery method. Switch off MSK 15, connect the correct cable, verify programming display. Do not disconnect. Proceed?','Unix-Übertragung noch nicht am Gerät erprobt. Funktionierende HEX und Wiederherstellung bereithalten. MSK 15 ausschalten, korrektes Kabel anschließen, Anzeige Programmierung prüfen. Nicht trennen. Fortfahren?')):return
        path=snapshot(raw,self.original);self.busy=True;self.progress.set(0);self.status.set(self.tr('Transferring…','Übertragung läuft…'))
        for w in self.controls:w.state(['disabled'])
        def worker():
            try:
                with (path/'serial.log').open('w') as log,Port(port) as s:s.transfer(raw,lambda i:self.q.put(('progress',i)),log)
                self.q.put(('done',str(path)))
            except Exception as e:self.q.put(('error',f'{e}\n{path}'))
        threading.Thread(target=worker,daemon=True).start()
    def poll(self):
        try:
            while True:
                kind,data=self.q.get_nowait()
                if kind=='progress':self.progress.set(data);self.status.set(f'{data}/288')
                else:
                    self.busy=False
                    for w in self.controls:w.state(['!disabled'])
                    self.status.set(data)
                    if kind=='done':messagebox.showinfo('MSK 15',self.tr('288/288 acknowledged. Disconnect cable, restart and verify reception.','288/288 bestätigt. Kabel abziehen, Gerät starten und Empfang prüfen.')+'\n'+data)
                    else:messagebox.showerror('MSK 15',self.tr('Transfer stopped; device may be partially programmed.','Übertragung abgebrochen; Gerät möglicherweise teilweise programmiert.')+'\n'+data)
        except queue.Empty:pass
        self.root.after(100,self.poll)
    def close(self):
        if self.busy:return
        try:CONFIG.mkdir(parents=True,exist_ok=True);(CONFIG/'desktop.json').write_text(json.dumps({'de':self.de,'port':self.port.get()}))
        except OSError:pass
        self.root.destroy()

if __name__=='__main__':
    if '--self-test' in sys.argv:
        d=call('blank'); assert len(d['slots'])==32
        d=call('profile',Draft=d['draft']); assert d['slots'][0]['Freq']=='11244'
        assert len(base64.b64decode(call('export',Draft=d['draft'])['raw']))==7488
        sys.exit(0)
    root=tk.Tk()
    try:app=App(root)
    except Exception as e:
        messagebox.showerror('MSK 15',str(e));root.destroy();sys.exit(1)
    root.mainloop()
