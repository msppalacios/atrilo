# How long until the first piece is there, with a voice that speaks at its own pace?
import subprocess,sys,time,os,tempfile,threading,math,array
ff,snd=sys.argv[1:3]
def go(sound,chunks,name):
    d=tempfile.mkdtemp()
    a=[ff,'-v','error','-probesize','32','-analyzeduration','0','-f','s16le','-ar','24000','-ac','1','-i','pipe:0']
    f='[0:a]loudnorm=I=-18:TP=-2,aresample=44100'
    if sound:
        a+=['-stream_loop','-1','-i',sound]
        f+=',aformat=channel_layouts=stereo[v];[1:a]aresample=44100,volume=-13.6dB[b];[v][b]amix=inputs=2:duration=first:normalize=0'
    a+=['-filter_complex',f+'[out]','-map','[out]','-c:a','aac','-b:a','112k','-f','hls','-hls_time','4','-hls_playlist_type','event','-hls_flags','temp_file','-hls_segment_filename',d+'/s%05d.ts',d+'/index.m3u8']
    t=time.time(); p=subprocess.Popen(a,stdin=subprocess.PIPE); sent=[0.0]; stop=[0]
    def feed():
        try:
            for wait,secs in chunks:
                time.sleep(wait)
                if stop[0]: return
                n=int(24000*secs); p.stdin.write(array.array('h',(int(9000*math.sin(i*.06)*abs(math.sin(i*.0003))) for i in range(n))).tobytes()); p.stdin.flush(); sent[0]+=secs
        except (BrokenPipeError,ValueError): pass
    th=threading.Thread(target=feed,daemon=True); th.start(); first=None
    while time.time()-t<30:
        if os.path.exists(d+'/index.m3u8'): first=time.time()-t; break
        time.sleep(.05)
    print('MIX',name,os.path.basename(sound or 'none'),'first piece after',first and round(first,1),'s, with',round(sent[0],1),'s of speech sent',flush=True)
    stop[0]=1; p.kill(); th.join(3)
S=['','shore','rain','drift','hush','lamp'] if len(sys.argv)<4 else sys.argv[3:]
for s in S:
    s=s and os.path.join(snd,s+'.mp3')
    go(s,[(.3,3)]*40,'steady 3 s sentences')
    go(s,[(1.5,3)]*20,'slow')
    go(s,[(.1,5),(.1,5),(.1,2)],'12 s then nothing')
    go(s,[(.1,60),(.1,60)],'all at once')
