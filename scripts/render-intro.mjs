// Rebuild embedded intro assets from the local MARGIN sources. Node 24, Chromium.
import {stripTypeScriptTypes} from "node:module"
import {mkdirSync,readFileSync,writeFileSync,existsSync} from "node:fs"
import {execFileSync} from "node:child_process"
import {resolve} from "node:path"
import {pathToFileURL} from "node:url"
const work=resolve("../.local/intro-build")
const out=resolve("internal/app/intro")
const src=resolve("../bilibili-margin-main/src/content/ui/intro")
const browser=process.env.CHROMIUM_PATH||"C:/Program Files/Google/Chrome/Application/chrome.exe"
mkdirSync(work,{recursive:true});mkdirSync(out,{recursive:true})
const text=n=>readFileSync(resolve(src,n+".ts"),"utf8")
const logo=text("logo").match(/const BILI = '([^']+)'/)[1]
writeFileSync(resolve(out,"tv.svg"),logo.replace('viewBox="0 0 24 24"','viewBox="0 1.32 24 21"').replace('fill="#fff"','fill="currentColor"'))
const code=stripTypeScriptTypes(text("engine").split("export { LOOKS")[0])
const preset=text("intro").match(/const P: Settings = (\{[\s\S]*?\n  \});/)[1]
const sample=process.argv.includes("--background-only")
for(const theme of ["dark","light"]){
 const html=resolve(work,theme+".html")
 const tags=sample?[106]:Array.from({length:107},(_,i)=>i)
 writeFileSync(html,`<!doctype html><meta charset=utf-8><body><script>
 ${code}
 const theme="${theme}",dark=theme==="dark",bg=dark?"#111112":"#f5f4f1",P=${preset};
 (async()=>{
 const canvas=document.createElement("canvas"); canvas.width=1152;canvas.height=720;
 const renderer=createRenderer(canvas);
 renderer.setLogo(await loadLogo(${JSON.stringify(logo)}));
 const result=[];
 for(const i of ${JSON.stringify(tags)}){
 const frame=frameAt(Math.min(105,i)/30,P);if(i===106){frame.uBare=0;frame.uPlateAlpha=0};renderer.render(frame,1152,720,204.8);
 result.push(canvas.toDataURL("image/webp",0.92).split(",")[1])
 }
 renderer.dispose(); document.body.textContent="BEGINFRAMES"+result.join("|")+"ENDFRAMES";
 })().catch(e=>document.body.textContent="render failed "+e.stack)
 </script></body>`)
 const buf=execFileSync(browser,["--headless=new","--no-first-run","--no-default-browser-check","--disable-background-networking","--disable-extensions","--user-data-dir="+resolve(work,"profile-"+theme),"--virtual-time-budget=10000","--dump-dom",pathToFileURL(html).href],{windowsHide:true,maxBuffer:67108864,timeout:210000,stdio:["ignore","pipe","pipe"],encoding:"utf8"})
 const list=buf.match(/BEGINFRAMES([A-Za-z0-9+|/=]+)ENDFRAMES/)?.[1].split("|")
 if(!list||list.length!==tags.length)throw Error(buf.slice(0,440))
 for(let j=0;j<tags.length;j++){const data=Buffer.from(list[j],"base64");if(data.length<120)throw Error("bad frame");writeFileSync(resolve(out,theme+"-"+tags[j]+".webp"),data)}
 console.log(theme+" frames: "+list.length)
}
