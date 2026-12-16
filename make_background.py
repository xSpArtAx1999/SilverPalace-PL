from PIL import Image,ImageOps,ImageDraw
import numpy as np
im=Image.open('artwork.webp').convert('RGB')
w,h=880,500
base=np.array([15,20,39]); bg=ImageOps.fit(im,(w,h),centering=(.60,.40)); a=np.asarray(bg).astype(float)*.15+base*.85
hero=im.resize((660,371),Image.Resampling.LANCZOS); hx,hy=220,-12
hh=371+hy; ww=w-hx; b=np.asarray(hero)[-hy:hh-hy,:ww].astype(float); yy,xx=np.mgrid[:hh,:ww];alpha=(.94*np.clip((xx-45)/225,0,1)*np.clip(1-np.maximum(yy-155,0)/130,0,1))[...,None];a[:hh,hx:]=a[:hh,hx:]*(1-alpha)+b*alpha
bg=Image.fromarray(np.uint8(a),'RGB'); overlay=Image.new('RGBA',(w,h));d=ImageDraw.Draw(overlay)
d.rounded_rectangle((22,204,858,348),radius=12,fill=(27,33,56,238),outline=(100,107,153,255),width=1)
d.line((38,205,120,205),fill=(160,145,204,255),width=2)
d.line((38,459,842,459),fill=(69,75,111,255))
bg=Image.alpha_composite(bg.convert('RGBA'),overlay).convert('RGB');bg.save('preview_background.png');open('background.bgra','wb').write(bg.transpose(Image.Transpose.FLIP_TOP_BOTTOM).convert('RGBA').tobytes('raw','BGRA'))
