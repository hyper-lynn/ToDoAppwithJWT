---
project: Go REST API (Todo App)
status: In Progress
started_date: 2026-06-02
last_updated: 2026-06-02
tags: [golang, backend, postgresql, gin-framework, obsidian-vault]
---

# 🚀 Go REST API Learning & Project Master Note

> **Course Reference:** [Go REST API for Beginners - Todo App with Gin, PostgreSQL & JWT Auth](https://www.youtube.com/watch?v=S069igHKUIw)

---

## 📅 Daily Progress Log & Troubleshoots

### 🟢 2026-06-02
- **Fixed Air Boot Error:** Windows ပေါ်မှာ `air` run တဲ့အခါ project root ထဲ Go ဖိုင်ရှာမတွေ့တဲ့ ပြဿနာကို `.air.toml` ရဲ့ `[build.windows]` အပိုင်းမှာ path လမ်းကြောင်း ပြင်ပြီး ဖြေရှင်းခဲ့သည်။
- **Concepts Mastered:** Pointer Pools (`*pgxpool.Pool`)၊ Resource Management (`defer`)၊ Data Validation (`binding`) နဲ့ Clean Architecture (`Repository Pattern`) တို့ရဲ့ အသုံးဝင်ပုံကို သဘောပေါက်ခဲ့သည်။

---

## 📋 Project Roadmap & Checklist

- [x] **Phase 1: Project Setup & Tools**
	- [x] Go Module Initialize (`go mod init`)
	- [x] Gin Framework Installation
	- [x] Hot Reload Setup (`air init` & Windows config fixed)
- [/] **Phase 2: Database & Architecture**
	- [x] PostgreSQL connection database initialization
	- [x] Database Connection Pool စနစ် ထည့်သွင်းခြင်း
	- [x] Todo Model နှင့် Input Binding Struct များ ဆောက်ခြင်း
- [ ] **Phase 3: Core CRUD Operations (Repository + Handlers)**
	- [/] Create Todo Endpoint -> *In Progress* [02:31:55](https://www.youtube.com/watch?v=S069igHKUIw&t=9115s)
	- [ ] Get All Todos & Get Single Todo
	- [ ] Update & Delete Todo
- [ ] **Phase 4: Advanced Features**
	- [ ] User Registration & Password Hashing (Bcrypt)
	- [ ] JWT Authentication Middleware [06:26:36](https://www.youtube.com/watch?v=S069igHKUIw&t=23196s)

---

## 💡 Core Architecture & Technical Notes

### 1. ဘာကြောင့် Pointer Pool (`pool *pgxpool.Pool`) သုံးရသလဲ။
Go ဘာသာစကားသည် Function ထဲသို့ variable ပို့လျှင် တန်ဖိုးများကို ပွားယူ (Copy) တတ်သည်။ Database Connection Pool ကြီးသည် ကြီးမားပြီး ၎င်းအတွင်း၌ Thread-safety အတွက် Mutex (Locks) များ ပါဝင်သောကြောင့် Copy လုံးဝ မကူးသင့်ပါ။ 
- **အကျိုးကျေးဇူး:** `*` (Pointer) သုံးခြင်းဖြင့် Memory ပေါ်ရှိ မူရင်းလိပ်စာ (Address) ကိုသာ ပို့ပေးပြီး Application တစ်ခုလုံးက စွမ်းဆောင်ရည် အကောင်းဆုံးဖြင့် မျှဝေသုံးစွဲနိုင်သည်။

### 2. Context (`ctx`) နှင့် `defer` ရဲ့ အခန်းကဏ္ဍ
- **`ctx` (Context):** Database သို့ အလုပ်တစ်ခု ခိုင်းသည့်အခါ Timeout (ဥပမာ- ၅ စက္ကန့်) သတ်မှတ်ရန် သုံးသည်။ သတ်မှတ်ချိန်အတွင်း အလုပ်မပြီးပါက Connection ကို ဖြတ်ချပြီး App ကြီး Hang မသွားအောင် ကာကွယ်ပေးသည်။
- **`defer`:** အလုပ်တစ်ခုပြီးလျှင် နောက်ဆုံးပိတ်မှ မဖြစ်မနေ လုပ်ဆောင်စေချင်သည့် ကုဒ် (ဥပမာ- `cancel()` သို့မဟုတ် `.Close()`) များတွင် သုံးသည်။ ကြားထဲတွင် Error တက်၍ Function ရပ်သွားပါစေဦးတော့ `defer` ကပ်ထားသောကုဒ်သည် နောက်ဆုံး၌ အလိုအလျောက် အလုပ်လုပ်ပြီး Memory Resource များကို ပြန်ရှင်းပေးသည်။



### 3. Data Binding (`binding:"required"`)
User ဆီမှ ဝင်လာသော Request JSON Data များကို စစ်ဆေးသည့် (Data Validation) စနစ်ဖြစ်သည်။
- **အကျိုးကျေးဇူး:** မရှိမဖြစ်လိုအပ်သော Field များ (ဥပမာ- Todo Title) ဗလာဖြစ်ပြီး ဝင်မလာစေရန် တံခါးဝမှ `400 Bad Request` ဖြင့် တားဆီးပေးသည်။

### 4. Repository Pattern (Clean Architecture)
Database Logic (SQL Queries) များနှင့် API Handlers (HTTP Request/Response) များကို သီးသန့် Layer ခွဲထုတ်ခြင်း ဖြစ်သည်။

[Client Request] ──> [Handler / Controller] ──> [Repository Layer] ──> [PostgreSQL DB]

- **Handler ၏ တာဝန်:** User ဆီမှ Data လက်ခံရန်၊ Bind လုပ်ရန်နှင့် Response ပြန်ရန်သာ ဖြစ်သည်။
- **Repository ၏ တာဝန်:** Database ထဲသို့ တကယ့် SQL Query များ မောင်းနှင်ရန် ဖြစ်သည်။
- **အကျိုးကျေးဇူး:** ကုဒ်များ ရှုပ်ပွမနေဘဲ သန့်ရှင်းခြင်း၊ နောက်ပိုင်းတွင် ကုဒ်ပြင်ရလွယ်ကူခြင်းနှင့် Unit Testing လုပ်ရလွယ်ကူခြင်း။

---

## 🛠️ Configuration & Code Snippets

### `.air.toml` (Windows Fixed Block)
```toml
[build.windows]
  args_bin = []
  bin = "tmp\\main.exe"
  cmd = "go build -o ./tmp/main.exe ./cmd/api" # Hot reload configuration for subdirectory entrypoint
  entrypoint = ["tmp\\main.exe"]