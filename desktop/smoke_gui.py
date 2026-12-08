"""Run in a graphical session or xvfb-run; no physical serial writes."""
import app
root=app.tk.Tk();a=app.App(root);root.update()
assert len(a.tree.get_children())==32
assert a.state['slots'][0]['Empty']
a.install(a.request('profile'));root.update()
assert a.state['slots'][0]['Freq']=='11244'
a.label.set('SAKUJA290 TEST');root.update()
assert len(app.base64.b64decode(a.request('export')['raw']))==7488
assert 'SAKUJA290 TEST' in a.boot.get()
a.language();root.update();a.language();root.update();root.destroy()
print('GUI smoke test passed')
