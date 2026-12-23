// Run inside the pinned Playwright container, credentials via stdin only.
const {chromium,expect}=require("@playwright/test");
const fs=require("node:fs");
(async()=>{
 const browser=await chromium.launch();
 try{
 const page=await browser.newPage({ignoreHTTPSErrors:true});
 const errors=[];
 page.on("pageerror",e=>errors.push(e.name));
 const target="https://caddy:8443";
 const button=name=>page.getByRole("button",{name,exact:true});
 await page.goto(target+"/admin");
 await expect(page.locator("section.page > p[role=status]")).toContainText("Sign in");
 await expect(button("Save draft")).toHaveCount(0);
 await page.goto(target+"/account");
 await page.getByLabel("Email",{exact:true}).fill("operator@example.invalid");
 await page.getByLabel(/^Password/).fill(fs.readFileSync(0,"utf8"));
 await button("Sign in").click();
 await page.getByRole("link",{name:"Catalogue administration"}).click();
 await page.getByLabel("Change reason").fill("Browser exercise");
 await page.getByText("Account access",{exact:true}).click();
 await page.getByRole("button",{name:/alpha@example.invalid/}).click();
 await expect(page.getByLabel("Account UUID")).not.toHaveValue("");
 await page.getByText("Import CSV",{exact:true}).click();
 await page.locator("textarea").fill("invalid,header");
 await button("Preview import").click();
 await expect(page.getByText("Incorrect CSV header")).toBeVisible();
 await button("New draft").click();
 await page.getByLabel("model",{exact:true}).fill("Browser private");
 await button("Save draft").click();
 await expect(page.getByText("explicit host requirement needed")).toBeVisible();
 await page.getByText("Audit trail",{exact:true}).click();
 await expect(page.getByText(/Browser exercise/).first()).toBeVisible();
 await page.getByRole("link",{name:"Published catalogue"}).click();
 await expect(page.locator("article")).toHaveCount(33);
 await expect(page.getByText("Disputed AI peak")).toBeVisible();
 await expect(page.getByText("Browser private")).toHaveCount(0);
 await page.getByText("View evidence").first().click();
 await expect(page.locator("article").first().getByRole("link").last()).toHaveAttribute("href",/^https:/);
 await page.setViewportSize({width:360,height:800});
 if(!await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth))throw Error("mobile overflow");
 if(errors.length)throw Error("page errors");
 console.log("Chromium HTTPS: guest denied, admin login, account selection, invalid preview, private draft, audit, published cards and evidence, 360px no overflow");
 }finally{await browser.close()}
})().catch(e=>{console.error(e.name,e.message.slice(0,500),e.stack.split("\n").filter(l=>l.includes("catalogue.cjs")).slice(-1));process.exitCode=1});
