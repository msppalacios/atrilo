// The one light of the app: a cover's colors, smeared the way a voice moves
// through a line. The shader is the approved one from docs/design/reference.
const SHADER = `precision highp float;uniform vec2 R;uniform float t,amp,mode,px,seed,dimm;uniform vec3 c0,c1,c2,c3;uniform sampler2D M;uniform vec4 shp;uniform vec2 ech,mv;uniform float live,cov,side,acc,gain,lean,pale,sh;uniform vec3 ac;uniform vec4 lay;
float h(vec2 p){p=fract(p*vec2(123.34,456.21));p+=dot(p,p+45.32);return fract(p.x*p.y);}
float n(vec2 p){vec2 i=floor(p),f=fract(p);f=f*f*f*(f*(f*6.-15.)+10.);return mix(mix(h(i),h(i+vec2(1,0)),f.x),mix(h(i+vec2(0,1)),h(i+vec2(1,1)),f.x),f.y);}
float aa,kk;
void fld(vec2 m){vec2 dr=vec2(sin(t*.31),cos(t*.27))*.14;aa=n(vec2(m.x*.75-t*.05,m.y*1.25)+seed*3.1+dr);float bb=n(vec2(m.x*1.1+t*.04,m.y*1.9+4.)+seed*1.7-dr);kk=aa*.62+bb*.38;}
float g(vec2 p){float a=h(p+seed),b=h(p+seed+17.3);return a+b-1.;}
float rampAt(vec2 p,float a){/* light that only falls away, from a height and lean that come from the cover */float u=p.y+lay.z*1.7*(p.x-.5)+.025*sin(p.x*2.2+seed*1.3)+(a-.5)*.07;float c=.32+.6*clamp(lay.x,0.,.6),w=max(.5,lay.y+.3);return clamp(.12+.76*(1.-smoothstep(c-w,c+w,u))+lay.w*1.3*(p.x-.5),0.,1.);}
vec3 pal(float x){x=clamp(x,0.,1.)*3.;vec3 c=mix(c0,c1,smoothstep(0.,1.,x));c=mix(c,c2,smoothstep(1.,2.,x));return mix(c,c3,smoothstep(2.,3.,x));}
void main(){vec2 p=gl_FragCoord.xy/R;p.y=1.-p.y;float as=R.y/R.x;vec2 q=vec2(p.x,p.y*as);vec3 col=vec3(0.);
 vec2 dr=vec2(sin(t*.31),cos(t*.27))*.14;
 /* flow: features are far wider than tall and lean one way, so no contour can close into a ball */
 float u=q.y+q.x*.17+.085*sin(q.x*2.4+seed*1.9+t*.11)+.035*sin(q.x*5.1-seed+t*.07);
 float a=n(vec2(q.x*.13-t*.02+seed*3.1,u*2.3+seed+dr.y)),b=n(vec2(q.x*.2+t*.015+4.,u*4.2+seed*1.7-dr.x));
 float st=n(vec2(q.x*.35,u*26.+seed))*.6+n(vec2(q.x*.22,u*70.))*.4;if(live>0.){st=n(vec2(q.x*.9+mv.x,u*26.+seed+mv.y*.3))*.62+n(vec2(q.x*.7-mv.x*1.4,u*70.+mv.y*.5))*.38;}
 float k=clamp((a*.74+b*.26-.1)*1.42,0.,1.);
 if(cov>.5&&mode<.5){/* A cover's light: its colors lie in slow waves, like the setup screens. How they lean, swell and crowd comes from the book, so that no two look alike. */
 vec2 v=vec2(h(vec2(seed,1.7)),h(vec2(seed,9.2)));float tall=1.4+1.2*v.y;/* a tall card carries no more waves than a wide one */q.y=p.y*min(as,.55);
 float u=q.y+q.x*(v.x-.5)*.5+(.05+.06*v.y)*sin(q.x*(1.8+2.6*v.x)+seed*1.9+t*.11)+.03*sin(q.x*(4.+3.*v.y)-seed+t*.07)+(n(vec2(q.x*1.2+seed*2.3,q.y*1.6))-.5)*.15;
 float a=n(vec2(q.x*(.5+.6*v.y)-t*.03+seed*3.1,u*tall*1.5+seed+dr.y)),b=n(vec2(q.x*1.1+t*.025+4.,u*tall*2.6+seed*1.7-dr.x));
 float sy=p.y*min(as,.45);float st=n(vec2(q.x*.35+mv.x*.5,sy*26.+seed+mv.y*.4))*.6+n(vec2(q.x*.22-mv.x*.7,sy*70.+mv.y*.6))*.4;
 float wave=clamp((a*.72+b*.28-.5)*1.4+.5,0.,1.);
 /* the further apart the colors, the more room they are given to pass into each other */float k=clamp((mix(rampAt(p,a),wave,.6+min(lean*3.,.3))-.5)*gain+.5-lean+(st-.5)*.07*smoothstep(.15,1.,side<0.?1.-p.x:p.x),0.,1.);
 col=pal(k);
 /* an accent rides the same waves as the rest, fullest toward one side: a soft swell that every book with one is sure to show */if(acc>0.){float at=v.y>.5?.78:.3,d=u-(v.x-.5)*.5*at-.04-.12*v.x,far=q.x-at;col=mix(col,ac,acc*exp(-d*d*38.-far*far*3.5)*(.7+.6*a));}
 /* the dark comes up in waves too, over a long reach */float f=mix(1.,smoothstep(shp.y,shp.x-.06,p.y+((wave-.5)*.28+(st-.5)*.03)*(1.-.35*pale)),shp.z);
 /* yellows turn olive and dirty when only darkened: they go by way of amber */float yl=clamp((min(col.r,col.g)-col.b)*1.6,0.,1.);col.g*=mix(1.,.8+.2*f,yl);/* a pale tint grays when multiplied down: its warmth deepens instead */col*=pow(vec3(f),mix(vec3(1.),vec3(.9,1.03,1.25),pale))*dimm;}
 else if(mode<.5){/* field */float s=smoothstep(.15,1.,p.x);k=clamp(k+(st-.5)*(.045*s+live*(.085+.04*s)),0.,1.);k=clamp(k-shp.w*(1.-.75*smoothstep(.35,1.05,p.x)),0.,1.);col=pal(k);float l=mix(1.,smoothstep(shp.y,shp.x,p.y+(a-.5)*.22+(st-.5)*.03),shp.z);col*=l*dimm;}
 else{/* smear */float L=(.08+.8*amp)*(.45+1.05*n(vec2(1.,q.y*7.+t*.35+seed)))*(.72+.56*n(vec2(3.,q.y*46.)));float eu=max(0.,ech.x-p.y);L*=1.+ech.y*eu;float sum=0.,w=0.;float j=h(gl_FragCoord.xy);for(int i=0;i<96;i++){float f=(float(i)+j)/96.;float ww=pow(1.-f,1.35);sum+=texture2D(M,vec2(p.x-f*L,p.y+ (n(vec2(p.x*2.,q.y*3.))-.5)*.004)).r*ww;w+=ww;}float e=sum/w;e=1.-exp(-e*3.1);col=pal(clamp(k*.9+p.x*.34-.08,0.,1.))*e*1.45*dimm;}
 /* held back for the words over it: toward black, a yellow by way of amber as ever, or toward white */if(sh>0.){float y2=clamp((min(col.r,col.g)-col.b)*1.6,0.,1.);col.g*=1.-.45*sh*y2;col*=1.-sh;}else col=mix(col,vec3(1.),-sh);
 col+=g(floor(gl_FragCoord.xy/px))*(cov>.5?mix(.034,.014,pale):.017)*(.2+.8*smoothstep(0.,.25,max(col.r,max(col.g,col.b))));
 col+= (h(gl_FragCoord.xy+3.)-.5)/255.;gl_FragColor=vec4(col,1.);}`;

export type Light = {
  pal: string[]
  t?: number
  seed?: number
  amp?: number
  mode?: 0 | 1
  cov?: 0 | 1
  live?: number
  mv?: [number, number]
  shp?: [number, number, number, number]
  ech?: [number, number]
  dim?: number
  /** How far the light is held back for what is written over it: toward black, or toward white when negative. */
  shade?: number
  px?: number
  mask?: HTMLCanvasElement
  /** How much more of the cover the ground takes than the light on it. */
  lean?: number
  /** A color beside the four, and how strongly it rides over them. */
  accent?: { hex: string; amount: number }
  /** A cover's own composition: where the light sits, how wide, its lean. */
  lay?: [number, number, number, number]
  side?: 1 | -1
}

type Ctx = { g: WebGLRenderingContext; u: Map<string, WebGLUniformLocation | null>; program: WebGLProgram }
const contexts = new WeakMap<HTMLCanvasElement, Ctx>()

function context(canvas: HTMLCanvasElement): Ctx | null {
  const have = contexts.get(canvas)
  if (have) return have.g.isContextLost() ? null : have
  const g = canvas.getContext('webgl', { preserveDrawingBuffer: true, antialias: false })
  if (!g || g.isContextLost()) return null
  // The system may take the drawing away, when it switches graphics or sleeps.
  // It is set up again once it is given back; without this it stays frozen.
  canvas.addEventListener('webglcontextlost', (e) => e.preventDefault(), { once: true })
  canvas.addEventListener('webglcontextrestored', () => contexts.delete(canvas), { once: true })
  const compile = (type: number, source: string) => {
    const shader = g.createShader(type)!
    g.shaderSource(shader, source)
    g.compileShader(shader)
    return shader
  }
  const program = g.createProgram()!
  g.attachShader(program, compile(g.VERTEX_SHADER, 'attribute vec2 a;void main(){gl_Position=vec4(a,0.,1.);}'))
  g.attachShader(program, compile(g.FRAGMENT_SHADER, SHADER))
  g.bindAttribLocation(program, 0, 'a')
  g.linkProgram(program)
  if (!g.getProgramParameter(program, g.LINK_STATUS)) return null
  g.useProgram(program)
  g.bindBuffer(g.ARRAY_BUFFER, g.createBuffer())
  g.bufferData(g.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), g.STATIC_DRAW)
  g.enableVertexAttribArray(0)
  g.vertexAttribPointer(0, 2, g.FLOAT, false, 0, 0)
  g.bindTexture(g.TEXTURE_2D, g.createTexture())
  for (const [key, value] of [
    [g.TEXTURE_WRAP_S, g.CLAMP_TO_EDGE],
    [g.TEXTURE_WRAP_T, g.CLAMP_TO_EDGE],
    [g.TEXTURE_MIN_FILTER, g.LINEAR],
    [g.TEXTURE_MAG_FILTER, g.LINEAR],
  ])
    g.texParameteri(g.TEXTURE_2D, key, value)
  g.texImage2D(g.TEXTURE_2D, 0, g.RGBA, 1, 1, 0, g.RGBA, g.UNSIGNED_BYTE, new Uint8Array([0, 0, 0, 255]))
  const made = { g, program, u: new Map() }
  contexts.set(canvas, made)
  return made
}

/** What was drawn, as a picture other canvases can take. Drawing the canvas itself
 * into another one can hold WebKit for 15 seconds. */
export function pixels(canvas: HTMLCanvasElement): HTMLCanvasElement {
  const { width, height } = canvas
  const g = contexts.get(canvas)!.g
  const all = new Uint8ClampedArray(width * height * 4)
  g.readPixels(0, 0, width, height, g.RGBA, g.UNSIGNED_BYTE, new Uint8Array(all.buffer))
  const out = document.createElement('canvas')
  out.width = width
  out.height = height
  const c = out.getContext('2d', { willReadFrequently: true })!
  const image = c.createImageData(width, height)
  // The first row read is the lowest one.
  for (let y = 0; y < height; y++) image.data.set(all.subarray(y * width * 4, (y + 1) * width * 4), (height - 1 - y) * width * 4)
  c.putImageData(image, 0, 0)
  return out
}

/** What was drawn inside a box, from the canvas's top left, evened out over four
 * pixels each way. Never through a second canvas: see readCover. */
export function seen(canvas: HTMLCanvasElement, left: number, top: number, width: number, height: number): Uint8ClampedArray {
  const g = contexts.get(canvas)?.g
  const x = Math.max(0, Math.floor(left / 4) * 4)
  const y = Math.max(0, Math.floor(top / 4) * 4)
  const across = Math.floor((Math.min(canvas.width, Math.ceil((left + width) / 4) * 4) - x) / 4)
  const down = Math.floor((Math.min(canvas.height, Math.ceil((top + height) / 4) * 4) - y) / 4)
  if (!g || across < 1 || down < 1) return new Uint8ClampedArray()
  const all = new Uint8Array(across * down * 64)
  // The first row read is the lowest one.
  g.readPixels(x, canvas.height - y - down * 4, across * 4, down * 4, g.RGBA, g.UNSIGNED_BYTE, all)
  const sum = new Uint32Array(across * down * 4)
  for (let i = 0; i < all.length; i++) {
    const at = i >> 2
    sum[(Math.floor(at / (across * 4)) >> 2) * across * 4 + ((at % (across * 4)) >> 2) * 4 + (i & 3)] += all[i]
  }
  return Uint8ClampedArray.from(sum, (v) => v / 16)
}

const rgb = (hex: string) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255) as [number, number, number]

export const mix = (a: string, b: string, m: number) =>
  '#' +
  rgb(a)
    .map((v, i) => Math.round((v * (1 - m) + rgb(b)[i] * m) * 255).toString(16).padStart(2, '0'))
    .join('')

// A cover's light keeps the cover's own colors. What is held back is only what
// makes an ugly light: a white or cream patch on a colored ground, and colors
// past what a cover needs. Worked in OKLab, where equal steps look equal.
const STRONG = 0.18
const BRIGHT = 0.78 // the lightest a color may be: a yellow stays yellow without glaring

type Lab = [number, number, number]
const lin = (c: number) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4)
const gam = (c: number) => Math.min(1, Math.max(0, c <= 0.0031308 ? 12.92 * c : 1.055 * c ** (1 / 2.4) - 0.055))

export function lab(hex: string): Lab {
  const [r, g, b] = rgb(hex).map(lin)
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b)
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b)
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b)
  return [
    0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s,
    1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s,
    0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s,
  ]
}

function hexOf([L, a, b]: Lab) {
  const l = (L + 0.3963377774 * a + 0.2158037573 * b) ** 3
  const m = (L - 0.1055613458 * a - 0.0638541728 * b) ** 3
  const s = (L - 0.0894841775 * a - 1.291485548 * b) ** 3
  const out = [
    4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
    -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
  ]
  return '#' + out.map((c) => Math.round(gam(c) * 255).toString(16).padStart(2, '0')).join('')
}

const within = (v: number, low: number, high: number) => Math.min(high, Math.max(low, v))

const chroma = (c: Lab) => Math.hypot(c[1], c[2])

// Lightness L, with the color no stronger than allowed.
function hold(color: Lab, L: number): Lab {
  const [, a, b] = color
  const c = chroma(color)
  const k = c > STRONG ? STRONG / c : 1
  return [L, a * k, b * k]
}

/** The same color, no lighter than given. */
export function shade(hex: string, L: number): string {
  const c = lab(hex)
  return hexOf(hold(c, Math.min(c[0], L)))
}

/** The same tint at another lightness. A faint tint of a dark color is kept as
 * full, for its lightness, as it looked there. */
export function toned(hex: string, L: number): string {
  const [, a, b] = lab(hex)
  const c = Math.hypot(a, b)
  // A pale tint stays gentle, or cream would turn to tan.
  const k = c < 0.01 ? 0 : Math.min(c * (L > 0.6 && lab(hex)[0] > 0.8 ? 2 : 3.5), 0.085) / c
  return hexOf([L, a * k, b * k])
}

/** An accent in its own tone, only kept from glaring or from sinking into the dark. */
export function gently(hex: string): string {
  const [L, a, b] = lab(hex)
  return hexOf(hold([0, a, b], Math.min(BRIGHT, Math.max(0.55, L))))
}

// Darkened, a yellow reads olive and a cream khaki. A painter turns them toward
// amber as they go down, and so does this.
function warm([L, a, b]: Lab): Lab {
  const c = Math.hypot(a, b)
  const hue = (Math.atan2(b, a) * 180) / Math.PI
  if (hue <= 62 || hue >= 125) return [L, a, b]
  const edge = Math.min(1, (125 - hue) / 20)
  const turned = ((hue - Math.min(hue - 62, Math.max(0, 0.82 - L) * 110) * edge) * Math.PI) / 180
  return [L, c * Math.cos(turned), c * Math.sin(turned)]
}

const hueOf = (c: Lab) => (Math.atan2(c[2], c[1]) * 180) / Math.PI
const yellow = (c: Lab) => chroma(c) > 0.04 && hueOf(c) > 62 && hueOf(c) < 104


// Four colors at equal steps along the way through those given.
function evenly(stops: Lab[]): Lab[] {
  const steps = stops.slice(1).map((s, i) => Math.hypot(s[0] - stops[i][0], s[1] - stops[i][1], s[2] - stops[i][2]))
  const all = steps.reduce((a, b) => a + b, 0)
  return [0, 1, 2, 3].map((n) => {
    let left = (all * n) / 3
    let i = 0
    while (i < steps.length - 1 && left > steps[i]) left -= steps[i++]
    const t = steps[i] ? within(left / steps[i], 0, 1) : 0
    return stops[i].map((v, k) => v + (stops[i + 1][k] - v) * t) as Lab
  })
}

const family = (x: Lab, y: Lab) => Math.min(chroma(x), chroma(y)) < 0.05 || Math.abs(((hueOf(x) - hueOf(y) + 540) % 360) - 180) < 55

// A dark ground with one far lighter color given twice leaves half the light in
// that color and crowds the whole crossing into one place. Within one family the
// four are spread evenly between them. Two hues are left as they are, since the
// way between them leads through gray.
function proportioned(stops: Lab[]): Lab[] | undefined {
  const [, mid, main, light] = stops
  if (main.some((v, i) => Math.abs(v - light[i]) > 0.01) || main[0] - mid[0] < 0.35) return
  // A neutral dark is left to lie under the color as black does.
  return chroma(mid) >= 0.04 && family(mid, main) ? evenly(stops) : undefined
}

// A yellow has no dark shade of its own: darkened or mixed with black it reads
// khaki. A light led by yellow is held up, its shades warmed toward amber, and
// only the fade below takes it to black.
function golden(stops: Lab[]): Lab[] {
  const main = stops[2]
  if (!yellow(main)) return stops
  return stops.map((c, i) => {
    const L = Math.max(c[0], [0.6, 0.68, 0, 0][i])
    if (chroma(c) >= 0.04) return warm([L, c[1] * Math.max(1, L / Math.max(c[0], 0.3)), c[2] * Math.max(1, L / Math.max(c[0], 0.3))])
    return warm([L, main[1] * 0.8, main[2] * 0.8])
  })
}

/** Four colors, dark to light, made safe to draw as a cover's light. */
export function calm(pal: string[]): string[] {
  const [dark, mid, main, light] = pal.map(lab)
  // A pale cover's own tints are already calm, and are drawn as they are.
  if ([dark, mid, main, light].every((c) => c[0] >= 0.79 && chroma(c) < 0.06)) return pal
  // A pale tint may stay higher: held low, cream is only brown.
  const ground = within(mid[0], 0.2, chroma(mid) >= 0.01 && chroma(mid) < 0.06 ? 0.76 : 0.68)
  // White or cream over a strong color takes that color's hue and stays close
  // above it, so that it mixes in and does not sit on top as a patch.
  const soft = (c: Lab): Lab => {
    const pale = chroma(c) < 0.06
    if (pale && chroma(mid) > 0.08) return hold([c[0], c[1] + mid[1] * 0.6, c[2] + mid[2] * 0.6], Math.min(c[0], ground + 0.16))
    return hold(c, Math.min(c[0], pale ? 0.82 : BRIGHT))
  }
  const stops = golden([hold(dark, within(dark[0], 0.1, ground)), hold(mid, ground), soft(main), soft(light)])
  return (proportioned(stops) ?? stops).map(hexOf)
}

/** Draws one frame. Returns false where WebGL is missing. */
export function light(canvas: HTMLCanvasElement, o: Light): boolean {
  const c = context(canvas)
  if (!c) return false
  const { g } = c
  const at = (name: string) => {
    if (!c.u.has(name)) c.u.set(name, g.getUniformLocation(c.program, name))
    return c.u.get(name)!
  }
  if (o.mask) g.texImage2D(g.TEXTURE_2D, 0, g.RGBA, g.RGBA, g.UNSIGNED_BYTE, o.mask)
  g.viewport(0, 0, canvas.width, canvas.height)
  g.uniform2f(at('R'), canvas.width, canvas.height)
  const scalars = { t: o.t ?? 0, amp: o.amp ?? 0.5, mode: o.mode ?? 0, px: o.px ?? 1.6, seed: o.seed ?? 1, dimm: o.dim ?? 1, live: o.live ?? 0, cov: o.cov ?? 0, side: o.side ?? 1, sh: o.shade ?? 0 }
  for (const [name, value] of Object.entries(scalars)) g.uniform1f(at(name), value)
  g.uniform4f(at('shp'), ...(o.shp ?? [0.35, 0.95, 1, 0]))
  g.uniform1f(at('acc'), o.accent?.amount ?? 0)
  g.uniform1f(at('lean'), o.lean ?? 0)
  g.uniform3f(at('ac'), ...rgb(o.accent?.hex ?? '#000000'))
  g.uniform4f(at('lay'), ...(o.lay ?? [0.3, 0.3, 0, 0]))
  g.uniform2f(at('ech'), ...(o.ech ?? [0, 0]))
  g.uniform2f(at('mv'), ...(o.mv ?? [0, 0]))
  ;const drawn = o.cov ? calm(o.pal) : o.pal.slice(0, 4)
  // The further apart the colors, the more room they are given to pass into each other.
  const range = lab(drawn[3])[0] - lab(drawn[0])[0]
  g.uniform1f(at('gain'), o.cov && range > 0.45 ? 1.3 - 0.35 * within((range - 0.45) / 0.3, 0, 1) : 1.3)
  ;drawn.forEach((hex, i) => g.uniform3f(at('c' + i), ...rgb(hex)))
  // A pale light is not dimmed.
  const pale = o.cov && drawn.every((hex) => lab(hex)[0] >= 0.79)
  g.uniform1f(at('pale'), pale ? 1 : 0)
  if (pale) g.uniform1f(at('dimm'), 1)
  g.drawArrays(g.TRIANGLES, 0, 3)
  return true
}
