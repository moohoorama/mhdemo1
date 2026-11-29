import sys, json
from PIL import Image
import numpy as np
from scipy import ndimage
SHEETS=[('s1.png',5,'0123456789+-%!:EXPMH'),('k1.png',4,'제턴치명막음상태회복학습이동력감'),('k2.png',4,'거격경계고공교기독동란략러리물박'),('k3.png',4,'반발방보복봉사소속수순신약어정중'),('k4.png',4,'찔책팔피필해혼화')]
H=160
out={}
for f,cols,chars in SHEETS:
    im=np.asarray(Image.open(f).convert('RGB')).astype(float)
    # whiteness: green channel high means white (magenta has G~0)
    a=np.clip((im[:,:,1]-40)/(215-40),0,1)
    rows=(len(chars)+cols-1)//cols
    if f=='k4.png': rows=2
    h,w=a.shape; ch,cw=h/rows,w/cols
    for i,c in enumerate(chars):
        r,k=divmod(i,cols)
        cell=a[int(r*ch):int((r+1)*ch), int(k*cw):int((k+1)*cw)]
        lab,n=ndimage.label(cell>.1)
        sizes=ndimage.sum(np.ones_like(cell),lab,range(1,n+1))
        cy,cx=cell.shape[0]/2,cell.shape[1]/2
        keep=np.zeros_like(cell,bool)
        for j,sz in enumerate(sizes,1):
            if sz<cell.size*0.0015: continue
            yy,xx=np.nonzero(lab==j)
            if sz<cell.size*0.01 and (abs(yy.mean()-cy)>cell.shape[0]*.42 or abs(xx.mean()-cx)>cell.shape[1]*.42): continue
            keep|=lab==j
        cell=cell*ndimage.binary_dilation(keep,iterations=3)
        ys,xs=np.nonzero(cell>.1)
        y0,y1,x0,x1=ys.min(),ys.max()+1,xs.min(),xs.max()+1
        out[c]=(cell, (y0,y1,x0,x1), f)
# common scale: per-sheet cell height -> line box. Use median glyph height of Hangul as reference
import statistics
refs={}
for c,(m,b,f) in out.items(): refs.setdefault(f,[]).append(b[1]-b[0])
digit=statistics.median(refs['s1.png'][:10])
sc={f:H*0.86/statistics.median(v) for f,v in refs.items()}
sc['s1.png']=H*0.86/digit
pad=4; x=0; y=0; rowh=0; W=2048; placed={}
crops={}
for c,(m,(y0,y1,x0,x1),f) in out.items():
    scale=sc[f]
    g=Image.fromarray((m[y0:y1,x0:x1]*255).astype('uint8'))
    g=g.resize((max(1,round((x1-x0)*scale)),max(1,round((y1-y0)*scale))),Image.LANCZOS)
    # baseline: center glyph vertically in line box for hangul/digits; symbols centered at their own middle
    crops[c]=g
sheet=Image.new('RGBA',(W,2048),(0,0,0,0))
meta={'height':H,'space':int(H*.3),'glyphs':{}}
for c,g in crops.items():
    gw,gh=g.size
    if x+gw+pad>W: x=0; y+=rowh+pad; rowh=0
    white=Image.new('RGBA',g.size,(255,255,255,255)); white.putalpha(g)
    sheet.paste(white,(x,y))
    oy=(H-gh)//2
    if c in '-+:': oy=(H-gh)//2
    meta['glyphs'][c]={'r':[x,y,gw,gh],'ox':2,'oy':oy,'adv':gw+4 if ord(c)<0xAC00 else gw+6}
    x+=gw+pad; rowh=max(rowh,gh)
sheet=sheet.crop((0,0,W,y+rowh))
sheet.save('glyphs.png'); json.dump(meta,open('glyphs.json','w'),ensure_ascii=False,indent=0)
print(sheet.size, scale)
