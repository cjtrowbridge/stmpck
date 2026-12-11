"""Build the editable specimen SVG, compact game atlas and labeled field plate."""
import math
import random
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent
# Stable atlas rows follow the inventory's mineral order.
MINERALS = [
    ('Stone', '#958973', '#756e64', '#bdb19e', 'smooth'),
    ('Iron', '#9e3832', '#573637', '#d48065', 'bands'),
    ('Copper', '#e7804a', '#70432e', '#ffc3a0', 'nuggets'),
    ('Tin', '#59aba9', '#345862', '#b6e9dc', 'crystals'),
    ('Gold', '#ecac29', '#785a2e', '#fff29a', 'nuggets'),
    ('Silver', '#cdddf1', '#586481', '#ffffff', 'veins'),
    ('Coal', '#3e444c', '#20242c', '#788493', 'bands'),
]
SIZE = 48
atlas = Image.new('RGBA', (SIZE*10, SIZE*7))
svg = ['<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 480 336">']
for row, (name, color, shadow, light, habit) in enumerate(MINERALS):
    for col in range(10):
        rng = random.Random(1109*row+col)
        tile = Image.new('RGBA',(144,144))
        draw = ImageDraw.Draw(tile)
        svg.append(f'<g id="{name.lower()}-{col+1}" transform="translate({col*48} {row*48})">')
        def face(points, fill):
            coords = [(round(x,1),round(y,1)) for x,y in points]
            svg.append('<polygon fill="'+fill+'" points="'+' '.join(f'{x},{y}' for x,y in coords)+'"/>')
            draw.polygon([(round(3*x),round(3*y)) for x,y in coords],fill=fill)
        n = rng.randint(6,10)
        width = rng.uniform(16,21)
        height = rng.uniform(12,19)
        lean = rng.uniform(-.23,.23)
        ring = []
        for i in range(n):
            a = (i+.25*rng.random())*math.tau/n
            ring.append((24+math.cos(a)*width*rng.uniform(.84,1.05)+lean*height*math.sin(a),26+math.sin(a)*height*rng.uniform(.84,1.05)))
        face(ring,shadow)
        crown = [(24+(x-24)*.86,21+(y-26)*.80) for x,y in ring]
        face(crown,color)
        for i in range(n):
            if ring[i][1]>27:
                face([crown[i-1],crown[i],ring[i],ring[i-1]],shadow if i%2 else color)
        if habit=='nuggets':
            for j in range(rng.randint(2,5)):
                x,y=rng.uniform(13,30),rng.uniform(17,27)
                w=rng.uniform(4,8);face([(x-w,y),(x-2,y-w),(x+w-2,y-w),(x+w,y),(x+2,y+3)],light)
                face([(x-w,y),(x+2,y+3),(x+w,y),(x+3,y+7),(x-w+2,y+4)],color)
        elif habit=='bands':
            slope=rng.uniform(-3,3)
            for j in range(rng.randint(2,3)):
                x=rng.uniform(10,15)+j;y=17+j*5
                face([(x,y+3),(x+11,y),(34-j,y-2+slope),(x+13,y+2),(x+3,y+5)],light if j==0 else shadow)
        elif habit=='crystals':
            for j in range(rng.randint(2,3)):
                x=15+j*7;y=rng.uniform(11,18);h=rng.uniform(12,17)
                face([(x-4,y+3),(x,y-2),(x+4,y+2),(x+2,y+h),(x-3,y+h+2)],light)
                face([(x,y+4),(x+4,y+2),(x+2,y+h),(x-1,y+h+2)],shadow)
        elif habit=='veins':
            x=rng.randint(19,26)
            face([(8,28),(x,22),(x+2,15),(35,11),(x+5,17),(x+4,23),(38,19),(32,23),(x,26)],light)
        else:
            face([crown[n//2],crown[(n//2+1)%n],crown[(n//2+2)%n],(rng.randint(18,27),20)],light)
        svg.append('</g>')
        atlas.paste(tile.resize((48,48),Image.Resampling.LANCZOS),(col*48,row*48))
svg.append('</svg>')
(ROOT/'ores.svg').write_text('\n'.join(svg)+'\n')
atlas.quantize(colors=240,method=Image.Quantize.FASTOCTREE,dither=Image.Dither.NONE).save(ROOT.parent/'view'/'ores.png',optimize=True)
atlas=Image.open(ROOT.parent/'view'/'ores.png').convert('RGBA')
plate=Image.new('RGB',(800,460),'#15272b');d=ImageDraw.Draw(plate)
font=ImageFont.truetype('DejaVuSans.ttf',19)
d.text((20,12),'Robinson   /   Ore specimens',font=ImageFont.truetype('DejaVuSerif.ttf',26),fill='#ffedcf')
for i,row in enumerate([4,2,6,5,1,3,0]):
    y=57+57*i
    d.text((20,y+10),MINERALS[row][0],font=font,fill='#f4e8d4')
    for j in range(10):
        tile=atlas.crop((48*j,48*row,48*j+48,48*row+48));plate.paste(tile,(119+67*j,y),tile)
plate.save(ROOT.parent/'examples'/'ore-specimens.webp',lossless=True,method=6)
