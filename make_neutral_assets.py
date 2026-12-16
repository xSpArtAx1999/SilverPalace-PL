"""Generate neutral local UI assets without using game artwork."""
from PIL import Image, ImageDraw
w,h=880,500
im=Image.new('RGB',(w,h),(15,20,39))
d=ImageDraw.Draw(im)
d.rounded_rectangle((22,204,858,348),radius=12,fill=(27,33,56),outline=(100,107,153))
d.line((38,205,120,205),fill=(160,145,204),width=2)
d.line((38,459,842,459),fill=(69,75,111))
with open('background.bgra','wb') as f:
    f.write(im.transpose(Image.Transpose.FLIP_TOP_BOTTOM).convert('RGBA').tobytes('raw','BGRA'))
icon=Image.new('RGBA',(48,48),(24,30,55,255)); d=ImageDraw.Draw(icon)
d.rounded_rectangle((5,5,42,42),radius=8,outline=(189,174,255,255),width=2)
d.polygon([(24,11),(37,24),(24,37),(11,24)],fill=(189,174,255,255))
icon.save('icon.png')
