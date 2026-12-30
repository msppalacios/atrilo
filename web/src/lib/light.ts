// The one light of the app: a cover's colors, smeared the way a voice moves
// through a line. The shader is the approved one from docs/design/reference.
const SHADER = `precision highp float;uniform vec2 R;uniform float t,amp,mode,px,seed,dimm;uniform vec3 c0,c1,c2,c3;uniform sampler2D M;uniform vec4 shp;uniform vec2 ech,mv;uniform float live,cov,mob,side;uniform vec4 lay;
float h(vec2 p){p=fract(p*vec2(123.34,456.21));p+=dot(p,p+45.32);return fract(p.x*p.y);}
float n(vec2 p){vec2 i=floor(p),f=fract(p);f=f*f*f*(f*(f*6.-15.)+10.);return mix(mix(h(i),h(i+vec2(1,0)),f.x),mix(h(i+vec2(0,1)),h(i+vec2(1,1)),f.x),f.y);}
float aa,kk;
void fld(vec2 m){vec2 dr=vec2(sin(t*.31),cos(t*.27))*.14;aa=n(vec2(m.x*.75-t*.05,m.y*1.25)+seed*3.1+dr);float bb=n(vec2(m.x*1.1+t*.04,m.y*1.9+4.)+seed*1.7-dr);kk=aa*.62+bb*.38;}
float g(vec2 p){float a=h(p+seed),b=h(p+seed+17.3);return a+b-1.;}
vec3 pal(float x){x=clamp(x,0.,1.)*3.;vec3 c=mix(c0,c1,smoothstep(0.,1.,x));c=mix(c,c2,smoothstep(1.,2.,x));return mix(c,c3,smoothstep(2.,3.,x));}
void main(){vec2 p=gl_FragCoord.xy/R;p.y=1.-p.y;float as=R.y/R.x;vec2 q=vec2(p.x,p.y*as);vec3 col=vec3(0.);
 vec2 dr=vec2(sin(t*.31),cos(t*.27))*.14;
 /* flow: features are far wider than tall and lean one way, so no contour can close into a ball */
 float u=q.y+q.x*.17+.085*sin(q.x*2.4+seed*1.9+t*.11)+.035*sin(q.x*5.1-seed+t*.07);
 float a=n(vec2(q.x*.13-t*.02+seed*3.1,u*2.3+seed+dr.y)),b=n(vec2(q.x*.2+t*.015+4.,u*4.2+seed*1.7-dr.x));
 float st=n(vec2(q.x*.35,u*26.+seed))*.6+n(vec2(q.x*.22,u*70.))*.4;if(live>0.){st=n(vec2(q.x*.9+mv.x,u*26.+seed+mv.y*.3))*.62+n(vec2(q.x*.7-mv.x*1.4,u*70.+mv.y*.5))*.38;}
 float k=clamp((a*.74+b*.26-.1)*1.42,0.,1.);
 if(cov>.5&&mode<.5){/* cover gradient: the first-loved field with its round spots melted into a straight ramp */
 float a=0.,k=0.,ws=0.;for(int i=-4;i<=4;i++){float o=float(i)*.11,w=1.-abs(float(i))/5.;fld(q+vec2(o,-o*.12));a+=aa*w;k+=kk*w;ws+=w;}
 a/=ws;k=clamp((k/ws-.18)*1.55,0.,1.);
 float ramp;if(mob>.5){ramp=clamp(.66-(p.y-.3)*.46+(p.x-.5)*.20+shp.w*(1.-p.x)*(1.-p.y)+.05*sin(p.x*2.3+p.y*3.1),0.,1.);}
 else{/* a wide band of light whose height and lean come from the cover */float u=p.y+lay.z*(p.x-.5)+.06*sin(p.x*2.6+seed*1.3)+(a-.5)*.14;float v=(u-lay.x)/lay.y;ramp=clamp(.10+.78*exp(-v*v)+lay.w*(p.x-.5),0.,1.);}
 k=mix(k,ramp,.72);a=mix(a,.5,.72);
 float sy=p.y*min(as,.45);float st=n(vec2(q.x*.35+mv.x*.5,sy*26.+seed+mv.y*.4))*.6+n(vec2(q.x*.22-mv.x*.7,sy*70.+mv.y*.6))*.4;
 float s=smoothstep(.15,1.,side<0.?1.-p.x:p.x);k=clamp(k+(st-.5)*.16*s,0.,1.);if(mob>.5)k=clamp(k-shp.w*(1.-.75*smoothstep(.35,1.05,p.x)),0.,1.);col=pal(k);col*=mix(1.,smoothstep(shp.y,shp.x,p.y+(a-.5)*.22+(st-.5)*.03),shp.z)*dimm;}
 else if(mode<.5){/* field */float s=smoothstep(.15,1.,p.x);k=clamp(k+(st-.5)*(.045*s+live*(.085+.04*s)),0.,1.);k=clamp(k-shp.w*(1.-.75*smoothstep(.35,1.05,p.x)),0.,1.);col=pal(k);float l=mix(1.,smoothstep(shp.y,shp.x,p.y+(a-.5)*.22+(st-.5)*.03),shp.z);col*=l*dimm;}
 else{/* smear */float L=(.08+.8*amp)*(.45+1.05*n(vec2(1.,q.y*7.+t*.35+seed)))*(.72+.56*n(vec2(3.,q.y*46.)));float eu=max(0.,ech.x-p.y);L*=1.+ech.y*eu;float sum=0.,w=0.;float j=h(gl_FragCoord.xy);for(int i=0;i<96;i++){float f=(float(i)+j)/96.;float ww=pow(1.-f,1.35);sum+=texture2D(M,vec2(p.x-f*L,p.y+ (n(vec2(p.x*2.,q.y*3.))-.5)*.004)).r*ww;w+=ww;}float e=sum/w;e=1.-exp(-e*3.1);col=pal(clamp(k*.9+p.x*.34-.08,0.,1.))*e*1.45*dimm;}
 col+=g(floor(gl_FragCoord.xy/px))*(cov>.5?.034:.017)*(.2+.8*smoothstep(0.,.25,max(col.r,max(col.g,col.b))));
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
  px?: number
  mask?: HTMLCanvasElement
  /** A cover's own composition: where the light sits, how wide, its lean. */
  lay?: [number, number, number, number]
  side?: 1 | -1
  wash?: boolean
}

type Ctx = { g: WebGLRenderingContext; u: Map<string, WebGLUniformLocation | null>; program: WebGLProgram }
const contexts = new WeakMap<HTMLCanvasElement, Ctx>()

function context(canvas: HTMLCanvasElement): Ctx | null {
  const have = contexts.get(canvas)
  if (have) return have
  const g = canvas.getContext('webgl', { preserveDrawingBuffer: true, antialias: false })
  if (!g) return null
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

const rgb = (hex: string) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255) as [number, number, number]

export const mix = (a: string, b: string, m: number) =>
  '#' +
  rgb(a)
    .map((v, i) => Math.round((v * (1 - m) + rgb(b)[i] * m) * 255).toString(16).padStart(2, '0'))
    .join('')

// The limits every cover's colors are held to, so that no cover can make an ugly
// light: nothing glaring, nothing neon, no hard jump, and white words stay
// readable anywhere on it. Worked in OKLab, where equal steps look equal.
const TOP = 0.63 // lightest: keeps 3:1 against the white of a heading
const STRONG = 0.14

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
const hue = (c: Lab) => ((Math.atan2(c[2], c[1]) * 180) / Math.PI + 360) % 360
const turned = (c: Lab, h: number): Lab => [c[0], chroma(c) * Math.cos((h * Math.PI) / 180), chroma(c) * Math.sin((h * Math.PI) / 180)]

// Yellow and lime turn to olive once they are no longer bright, so they lean to
// amber or to green instead.
function sweet(c: Lab): Lab {
  const h = hue(c)
  return chroma(c) < 0.05 || h < 80 || h > 135 ? c : turned(c, h <= 112 ? 74 : 142)
}

// Lightness L, with the color no stronger than allowed.
function hold(color: Lab, L: number): Lab {
  const [, a, b] = color
  const c = chroma(color)
  const k = c > STRONG ? STRONG / c : 1
  return [L, a * k, b * k]
}

/** Four colors, dark to light, made safe to draw as a cover's light. */
export function calm(pal: string[]): string[] {
  let [dark, mid, main, light] = pal.map(lab).map(sweet)
  // Two loud colors far apart around the wheel fight, unless the light is warm.
  const apart = ((hue(main) - hue(mid) + 540) % 360) - 180
  if (chroma(mid) > 0.06 && chroma(main) > 0.06 && Math.abs(apart) > 100 && !(hue(main) > 20 && hue(main) < 90)) {
    const near = hue(mid) + Math.sign(apart) * 55
    ;[main, light] = [turned(main, near), turned(light, near)]
  }
  const ground = within(mid[0], 0.24, 0.5)
  // The strong light stands clear of its ground, but never far above it.
  // White or cream over a colored ground takes the ground's own hue and stays
  // close above it, so that it mixes in and does not sit on top as a patch.
  const pale = (c: Lab) => chroma(c) < 0.06 && chroma(mid) > 0.035
  const tint = (c: Lab): Lab => (pale(c) ? [c[0], c[1] + mid[1] * 0.6, c[2] + mid[2] * 0.6] : c)
  const peak = within(main[0], ground + 0.06, Math.min(TOP, pale(main) ? ground + 0.14 : Math.max(ground + 0.3, 0.58)))
  return [
    hold(dark, within(dark[0], 0.14, ground - 0.06)),
    hold(mid, ground),
    hold(tint(main), peak),
    hold(tint(light), within(light[0], peak - 0.04, Math.min(TOP, peak + 0.05))),
  ].map(hexOf)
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
  const scalars = { t: o.t ?? 0, amp: o.amp ?? 0.5, mode: o.mode ?? 0, px: o.px ?? 1.6, seed: o.seed ?? 1, dimm: o.dim ?? 1, live: o.live ?? 0, cov: o.cov ?? 0, mob: o.wash || o.pal[2] === '#fe8a60' ? 1 : 0, side: o.side ?? 1 }
  for (const [name, value] of Object.entries(scalars)) g.uniform1f(at(name), value)
  g.uniform4f(at('shp'), ...(o.shp ?? [0.35, 0.95, 1, 0]))
  g.uniform4f(at('lay'), ...(o.lay ?? [0.3, 0.3, 0, 0]))
  g.uniform2f(at('ech'), ...(o.ech ?? [0, 0]))
  g.uniform2f(at('mv'), ...(o.mv ?? [0, 0]))
  ;(o.cov ? calm(o.pal) : o.pal.slice(0, 4)).forEach((hex, i) => g.uniform3f(at('c' + i), ...rgb(hex)))
  g.drawArrays(g.TRIANGLES, 0, 3)
  return true
}
