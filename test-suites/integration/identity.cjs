// Executed inside the pinned Playwright image by scripts/p5.
const {chromium} = require("@playwright/test");
const assert = require("node:assert/strict");
(async () => {
 const browser = await chromium.launch();
 try {
 const page = await browser.newPage({ignoreHTTPSErrors:true});
 const password = require("node:fs").readFileSync(0,"utf8");
 await page.goto("https://caddy:8443/account");
 async function login(email){
  await page.getByLabel("Email",{exact:true}).fill(email);
  await page.getByLabel(/^Password/).fill(password);
  await page.getByRole("button",{name:"Sign in",exact:true}).click();
  await page.getByRole("heading",{name:email}).waitFor();
 }
 await login("alpha@example.invalid");
 // Delay a real profile read after the network response, even if later cancelled.
 await page.evaluate(async ()=>{
  const original=window.fetch.bind(window);
  let release;
  const barrier=new Promise(resolve=>release=resolve);
  window.resumeProfile=release;
  await new Promise(resolve=>{
    window.fetch=async (...args)=>{
      const response=await original(...args);
      if(response.url.endsWith("/CurrentUser")){
        window.fetch=original;
        const body=await response.clone().json();
        if(body.user.email!=="alpha@example.invalid")throw Error("wrong delayed account");
        window.proof=body.csrf;
        resolve();
        await barrier;
      }
      return response;
    };
    window.dispatchEvent(new Event("focus"));
  });
  const logout=await original("/rpc/edgeatlas.v1.IdentityService/SignOut",{method:"POST",headers:{"Content-Type":"application/json","X-CSRF":window.proof},body:"{}"});
  if(!logout.ok)throw Error("sign out failed");
  delete window.proof;
  window.dispatchEvent(new Event("focus"));
 });
 await login("beta@example.invalid");
 await page.evaluate(()=>window.resumeProfile());
 await page.waitForTimeout(500);
 assert.ok(await page.getByRole("heading",{name:"beta@example.invalid"}).isVisible());
 assert.ok(await page.evaluate(async()=>!document.body.innerText.includes("alpha@")&&!document.cookie&&localStorage.length===0&&sessionStorage.length===0&&(await caches.keys()).length===0&&(await indexedDB.databases()).length===0));
 await page.getByRole("button",{name:"Sign out",exact:true}).click();
 await page.getByRole("button",{name:"Sign in",exact:true}).waitFor();
 console.log("T06 Chromium same tab A sign-out, B sign-in, delayed A completion, B only; JS storage, CacheStorage and IndexedDB empty");
 } finally {await browser.close()}
})().catch(e=>{console.error(e.name,e.message.split("\n")[0]);process.exitCode=1});
