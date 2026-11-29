import assert from "node:assert/strict";
import {spawn} from "node:child_process";
import {createRequire} from "node:module";
import {resolve} from "node:path";
import {setTimeout as delay} from "node:timers/promises";
const require=createRequire(resolve(process.env.PLAYWRIGHT_DIR,"package.json"));
const {chromium,webkit}=require("playwright");
const server=spawn(process.execPath,["node_modules/vite/bin/vite.js","--host","127.0.0.1","--port","4179","--strictPort"],{stdio:"inherit"});
try{
 let ready=false;
 for(let n=0;n<80;n++){try{if((await fetch("http://127.0.0.1:4179/")).ok){ready=true;break}}catch{}await delay(250)}
 assert.ok(ready,"Vite server did not start");
 for(const engine of [chromium,webkit]){
  const browser=await engine.launch();
  try{
   for(const viewport of [{width:1000,height:760},{width:320,height:520}]){
    for(const colorScheme of ["light","dark"]){
     const page=await browser.newPage({viewport,colorScheme});
     try{
      await page.goto("http://127.0.0.1:4179/");
      await page.getByRole("button",{name:"关于 Observer",exact:true}).click();
      const about=page.getByRole("dialog",{name:"关于 Observer"});
      await about.waitFor();
      const actual=await about.evaluate(el=>{
       const style=getComputedStyle(el),name=el.querySelector(".ui-about-name"),title=el.querySelector(".ui-about-head h2");
       return {width:el.getBoundingClientRect().width,height:el.getBoundingClientRect().height,padding:parseFloat(style.paddingLeft),nameColor:getComputedStyle(name).color,headColor:getComputedStyle(title).color,text:getComputedStyle(el.querySelector(".ui-about")).color,nameSize:parseFloat(getComputedStyle(name).fontSize),titleSize:parseFloat(getComputedStyle(title).fontSize)}
      });
      // Native dialog UA max-width can impose 16px margins instead of 12px.
      // Require the intended desktop width, and a bounded narrow layout.
      const desiredWidth=Math.min(380,viewport.width-24);
      const minimumWidth=Math.min(380,viewport.width-32);
      assert.ok(actual.width>=minimumWidth-1&&actual.width<=desiredWidth+1,JSON.stringify(actual));
      assert.equal(actual.padding,20);
      assert.ok(actual.height<=viewport.height-24+1);
      assert.equal(actual.nameColor,actual.text);
      assert.equal(actual.headColor,actual.text);
      assert.equal(actual.nameSize,20);
      assert.equal(actual.titleSize,15);
      await about.getByRole("button",{name:"关闭关于"}).click();
      await page.getByRole("button",{name:"查看完整源码"}).click();
      const source=page.locator("dialog.observation-dialog");
      await source.waitFor();
      const previous=await source.evaluate(el=>({width:el.getBoundingClientRect().width,padding:parseFloat(getComputedStyle(el).paddingLeft)}));
      assert.ok(Math.abs(previous.width-Math.min(760,viewport.width*.9))<2,JSON.stringify(previous));
      assert.equal(previous.padding,0);
      await source.getByRole("button",{name:"关闭",exact:true}).click();
     }finally{await page.close()}
    }
   }
  }finally{await browser.close()}
 }
 console.log("Observer about geometry and existing source dialog passed in Chromium and WebKit");
}finally{server.kill()}
