/* one light for the whole app: the cover's colours, smeared the way a voice moves through a line */
const LFS=`precision highp float;uniform vec2 R;uniform float t,amp,mode,px,seed,dimm;uniform vec3 c0,c1,c2,c3;uniform sampler2D M;uniform vec4 shp;uniform vec2 ech,mv;uniform float live,cov,mob;
float h(vec2 p){p=fract(p*vec2(123.34,456.21));p+=dot(p,p+45.32);return fract(p.x*p.y);}
float n(vec2 p){vec2 i=floor(p),f=fract(p);f=f*f*f*(f*(f*6.-15.)+10.);return mix(mix(h(i),h(i+vec2(1,0)),f.x),mix(h(i+vec2(0,1)),h(i+vec2(1,1)),f.x),f.y);}
float aa,kk;
void fld(vec2 m){vec2 dr=vec2(sin(t*.31),cos(t*.27))*.14;aa=n(vec2(m.x*.75-t*.05,m.y*1.25)+seed*3.1+dr);float bb=n(vec2(m.x*1.1+t*.04,m.y*1.9+4.)+seed*1.7-dr);kk=aa*.62+bb*.38;}
float corner(vec2 c){float s=0.;for(int i=-2;i<=2;i++)for(int j=-2;j<=2;j++){fld(c+vec2(float(i)*.22,float(j)*.09));s+=kk;}return clamp((s/25.-.18)*1.55,0.,1.);}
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
 else{ramp=mix(mix(corner(vec2(.1,.1*as)),corner(vec2(.9,.1*as)),p.x),mix(corner(vec2(.1,.9*as)),corner(vec2(.9,.9*as)),p.x),p.y);}
 k=mix(k,ramp,.72);a=mix(a,.5,.72);
 float st=n(vec2(q.x*.35,q.y*26.+seed))*.6+n(vec2(q.x*.22,q.y*70.))*.4;
 float s=smoothstep(.15,1.,p.x);k=clamp(k+(st-.5)*.16*s,0.,1.);k=clamp(k-shp.w*(1.-.75*smoothstep(.35,1.05,p.x)),0.,1.);col=pal(k);col*=mix(1.,smoothstep(shp.y,shp.x,p.y+(a-.5)*.22+(st-.5)*.03),shp.z)*dimm;}
 else if(mode<.5){/* field */float s=smoothstep(.15,1.,p.x);k=clamp(k+(st-.5)*(.045*s+live*(.085+.04*s)),0.,1.);k=clamp(k-shp.w*(1.-.75*smoothstep(.35,1.05,p.x)),0.,1.);col=pal(k);float l=mix(1.,smoothstep(shp.y,shp.x,p.y+(a-.5)*.22+(st-.5)*.03),shp.z);col*=l*dimm;}
 else{/* smear */float L=(.08+.8*amp)*(.45+1.05*n(vec2(1.,q.y*7.+t*.35+seed)))*(.72+.56*n(vec2(3.,q.y*46.)));float eu=max(0.,ech.x-p.y);L*=1.+ech.y*eu;float sum=0.,w=0.;float j=h(gl_FragCoord.xy);for(int i=0;i<96;i++){float f=(float(i)+j)/96.;float ww=pow(1.-f,1.35);sum+=texture2D(M,vec2(p.x-f*L,p.y+ (n(vec2(p.x*2.,q.y*3.))-.5)*.004)).r*ww;w+=ww;}float e=sum/w;e=1.-exp(-e*3.1);col=pal(clamp(k*.9+p.x*.34-.08,0.,1.))*e*1.45*dimm;}
 col+=g(floor(gl_FragCoord.xy/px))*(cov>.5?.034:.017)*(.2+.8*smoothstep(0.,.25,max(col.r,max(col.g,col.b))));
 col+= (h(gl_FragCoord.xy+3.)-.5)/255.;gl_FragColor=vec4(col,1.);}`;
const LT={};
function light(cv,o){let L=LT[cv.id];if(!L||L.cv!==cv){const g=cv.getContext('webgl',{preserveDrawingBuffer:true,antialias:false});const S=(y,s)=>{const x=g.createShader(y);g.shaderSource(x,s);g.compileShader(x);if(!g.getShaderParameter(x,g.COMPILE_STATUS))throw Error(g.getShaderInfoLog(x));return x};const P=g.createProgram();g.attachShader(P,S(g.VERTEX_SHADER,'attribute vec2 a;void main(){gl_Position=vec4(a,0.,1.);}'));g.attachShader(P,S(g.FRAGMENT_SHADER,LFS));g.linkProgram(P);g.useProgram(P);g.bindBuffer(g.ARRAY_BUFFER,g.createBuffer());g.bufferData(g.ARRAY_BUFFER,new Float32Array([-1,-1,3,-1,-1,3]),g.STATIC_DRAW);g.enableVertexAttribArray(0);g.bindAttribLocation(P,0,'a');g.vertexAttribPointer(g.getAttribLocation(P,'a'),2,g.FLOAT,false,0,0);const T=g.createTexture();g.bindTexture(g.TEXTURE_2D,T);for(const[k,v]of[[g.TEXTURE_WRAP_S,g.CLAMP_TO_EDGE],[g.TEXTURE_WRAP_T,g.CLAMP_TO_EDGE],[g.TEXTURE_MIN_FILTER,g.LINEAR],[g.TEXTURE_MAG_FILTER,g.LINEAR]])g.texParameteri(g.TEXTURE_2D,k,v);g.texImage2D(g.TEXTURE_2D,0,g.RGBA,1,1,0,g.RGBA,g.UNSIGNED_BYTE,new Uint8Array([0,0,0,255]));L=LT[cv.id]={cv,g,u:n=>g.getUniformLocation(P,n)}}
 const g=L.g,hx=c=>[1,3,5].map(i=>parseInt(c.slice(i,i+2),16)/255);if(o.mask)g.texImage2D(g.TEXTURE_2D,0,g.RGBA,g.RGBA,g.UNSIGNED_BYTE,o.mask);g.viewport(0,0,cv.width,cv.height);g.uniform2f(L.u('R'),cv.width,cv.height);const f={t:o.t||0,amp:o.amp??.5,mode:o.mode||0,px:o.px||1.6,seed:o.seed||1,dimm:o.dim??1};for(const k in f)g.uniform1f(L.u(k),f[k]);g.uniform4f(L.u('shp'),...(o.shp||[.35,.95,1,0]));g.uniform2f(L.u('ech'),...(o.ech||[0,0]));g.uniform2f(L.u('mv'),...(o.mv||[0,0]));g.uniform1f(L.u('live'),o.live||0);g.uniform1f(L.u('cov'),o.cov||0);g.uniform1f(L.u('mob'),o.pal[2]=='#fe8a60'?1:0);o.pal.forEach((c,i)=>g.uniform3f(L.u('c'+i),...hx(c)));g.drawArrays(g.TRIANGLES,0,3)}
