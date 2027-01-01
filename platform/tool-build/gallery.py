"""Render the Go display protocol without an attached handheld."""
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont
import math

out = Path("docs/screens")
font = ".scratch/sdk/miyoo/app/wqy-microhei.ttc"
out.mkdir(exist_ok=True)
for file in Path(".scratch/frames").glob("*.txt"):
    canvas = Image.new("RGB", (640, 480))
    draw = ImageDraw.Draw(canvas)
    for line in file.read_text().splitlines():
        if line == "F":
            break
        kind, x, y, w, h, color, label = line.split(" ", 6)
        x, y, w, h = map(int, (x, y, w, h))
        if kind == "R":
            draw.rectangle((x, y, x+w-1, y+h-1), "#"+color)
        elif kind == "T":
            face = ImageFont.truetype(font, h)
            while face.getlength(label) > w:
                label = label[:-1]
            draw.text((x, y), label, "#"+color, font=face)
    canvas.save(out / (file.stem+".png"), optimize=True)

ink, lime = "#10171f", "#b4f77c"
def mark(d, x, y, k):
    for j, row in enumerate(["11111110","10000111","10100111","11111111","11011011","10000011","11011011","11111111"]):
        for i, bit in enumerate(row):
            d.rectangle((x+i*k,y+j*k,x+(i+1)*k-1,y+(j+1)*k-1),lime if bit=="1" else ink)

icon=Image.new("RGBA",(128,128))
d=ImageDraw.Draw(icon)
d.rounded_rectangle((0,0,127,127),radius=26,fill=ink)
mark(d,20,20,11)
icon.save("apps/minipick/icon.png")
hero=Image.new("RGB",(1600,520),ink)
d=ImageDraw.Draw(hero)
for i in range(120):
    x=890+(i*313)%708
    y=24+(i*i*77)%260
    d.rectangle((x,y,x+3,y+3),"#99a8d4")
for i in range(-13,14):
    r=int(math.sqrt(179-i*i))
    d.rectangle((1290-r*9,202+i*9,1290+r*9,210+i*9),lime)
for i in range(110):
    x=720+8*i
    for j, color in enumerate(["#728dd1","#415486","#263353","#192335"]):
        y=round((610-i*5+90*j+52*math.sin(i/8+j*4)+20*math.cos(i/3+j))/8)*8
        if y<520:
            d.rectangle((x,y,x+7,520),color)
for x,y,k in [(1460,235,10),(1530,204,12),(1350,347,7),(1170,400,6),(1260,378,9),(1100,466,4)]:
    for i in range(13):
        w=(i//4+1+i%4)*k
        d.rectangle((x-w,y+i*k,x+w,y+(i+1)*k),ink)
    d.rectangle((x-k,y+13*k,x+k,520),ink)
mark(d,88,160,18)
def text(x,y,s,size,color,face=font):
    d.text((x,y),s,color,font=ImageFont.truetype(face,size))
text(88,70,"MIYOO MINI PLUS    /    OPEN SOURCE",27,lime)
text(265,124,"MiniPick",143,"#f4f6ec",".scratch/sdk/miyoo/app/Exo-2-Bold-Italic_Universal.ttf")
text(88,365,"Less scrolling. More playing.",48,"#c1cedc")
hero.save("docs/banner.png",optimize=True)
