#!/usr/bin/env python3
"""Build twice in independent directories; never publish game assets."""
import argparse, hashlib, json, os, pathlib, re, shutil, struct, subprocess, tempfile, zlib
GO_VERSION = 'go1.23.2'
SOURCES = ('go.mod','core.go','core_test.go','main_windows.go','gui_windows.go','replace_unix.go','replace_windows.go')
ASSETS = {
    'payload.pak':'eb64826f648138731e2513bc377ffe32981b4f8b7cf118ca23272abd77086329',
    'background.bgra':'9e6448e88b4c9a9368468704003c675fd7b42aa1cad0fd8d3e89ca83bab0c721',
    'icon.png':'803115ef2973e3198234e97e00815aa2826598c8b8c3f21ff5e9de1d57f1fd94',
    'icon_windows_amd64.syso':'b1e0ed6a9a82df05852dce079c692d652d8c627117537f15dc36ae720a04b598',
}
FLAGS = ['-trimpath','-buildvcs=false','-ldflags=-s -w -H=windowsgui -buildid=']

def sha(p): return hashlib.sha256(p.read_bytes()).hexdigest()
def png():
    def chunk(t,b): return struct.pack('>I',len(b))+t+b+struct.pack('>I',zlib.crc32(t+b)&0xffffffff)
    return b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR',struct.pack('>IIBBBBB',48,48,8,6,0,0,0))+chunk(b'IDAT',zlib.compress((b'\0'+bytes([24,30,55,255])*48)*48))+chunk(b'IEND',b'')

def main():
    p=argparse.ArgumentParser(); p.add_argument('--mode',choices=['fixture','release'],required=True); p.add_argument('--source',type=pathlib.Path,default=pathlib.Path(__file__).resolve().parent); p.add_argument('--assets',type=pathlib.Path); p.add_argument('--out',type=pathlib.Path,required=True); a=p.parse_args()
    root=a.source.resolve(); out=a.out.resolve()
    if out.exists(): raise SystemExit('Output directory must not exist.')
    env=os.environ.copy(); env.update(GOTOOLCHAIN='local',GOFLAGS='',GOENV='off',GOWORK='off',GOPROXY='off',GOSUMDB='off',CGO_ENABLED='0',GOAMD64='v1',GOEXPERIMENT='')
    env.pop('GOOS',None); env.pop('GOARCH',None)
    if subprocess.check_output(['go','env','GOVERSION'],env=env,text=True).strip()!=GO_VERSION: raise SystemExit('Required: '+GO_VERSION)
    if a.mode=='release':
        if a.assets is None: raise SystemExit('Release requires local authorized assets.')
        for name,h in ASSETS.items():
            if sha(a.assets/name)!=h: raise SystemExit('Asset hash mismatch: '+name)
    out.mkdir(parents=True)
    with tempfile.TemporaryDirectory(prefix='sppl-repro-') as tmp:
        bins=[]
        for i in range(2):
            d=pathlib.Path(tmp)/('build-'+str(i)); d.mkdir()
            for name in SOURCES: shutil.copyfile(root/name,d/name)
            if a.mode=='release':
                for name in ASSETS: shutil.copyfile(a.assets/name,d/name)
            else:
                # Explicit test-only replacement; production code on disk stays intact.
                (d/'payload.pak').write_bytes(b'SPPL TEST FIXTURE - NOT A GAME PAK\n')
                (d/'background.bgra').write_bytes(bytes([39,20,15,255])*880*500)
                (d/'icon.png').write_bytes(png())
                core=d/'core.go'; s=core.read_text(encoding='utf-8'); s,n=re.subn(r'const current = "[0-9a-f]{64}"','const current = "'+sha(d/'payload.pak')+'"',s)
                if n!=1: raise SystemExit('Unexpected hash declaration')
                core.write_bytes(s.encode('utf-8'))
            testenv=env.copy(); testenv.pop('SPPL_OLD_PAK_TEST',None)
            subprocess.run(['go','test','-count=1','-v','./...'],cwd=d,env=testenv,check=True)
            win=dict(env,GOOS='windows',GOARCH='amd64')
            target=d/'installer.exe'; subprocess.run(['go','build',*FLAGS,'-o',str(target),'.'],cwd=d,env=win,check=True)
            bins.append(target)
        hashes=[sha(b) for b in bins]
        if hashes[0]!=hashes[1]: raise SystemExit('FAIL: independently built binaries differ: '+str(hashes))
        filename='SilverPalace_PL_Instalator_v0.6_REPRO.exe' if a.mode=='release' else 'TEST_ONLY_DO_NOT_DISTRIBUTE.exe'
        shutil.copyfile(bins[0],out/filename)
        report={'mode':a.mode,'toolchain':GO_VERSION,'target':'windows/amd64','flags':FLAGS,'sources':{n:sha(root/n) for n in SOURCES},'assets':{n:sha(bins[0].parent/n) for n in (ASSETS if a.mode=='release' else ('payload.pak','background.bgra','icon.png'))},'build_sha256':hashes,'identical':True,'fixture_source_modified':a.mode=='fixture'}
        (out/'BUILD_REPORT.json').write_text(json.dumps(report,indent=2)+'\n',encoding='utf-8')
        (out/'SHA256.txt').write_text(hashes[0]+'  '+filename+'\n',encoding='ascii')
        print('PASS: identical builds:',hashes[0])

if __name__=='__main__': main()
