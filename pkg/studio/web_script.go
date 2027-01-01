package studio

const studioAppJS = `"use strict";
(() => {
const TOKEN = document.querySelector('meta[name="fn-token"]').content;
const $ = id => document.getElementById(id);
const $$ = (sel, root) => Array.from((root || document).querySelectorAll(sel));
const VIEWS = ["status", "sites", "configs", "server", "history"];
const TEXT = {
  skip: ["رفتن به محتوا", "Skip to content"], nav: ["بخش‌ها", "Sections"], lang: ["زبان", "Language"], theme: ["پوسته", "Theme"],
  nav_status: ["وضعیت", "Status"], nav_sites: ["بررسی سایت", "Site check"], nav_configs: ["کانفیگ‌ها", "Configs"],
  nav_server: ["سرور", "Server"], nav_history: ["تاریخچه", "History"],
  theme_dark: ["تیره", "Dark"], theme_light: ["روشن", "Light"], shortcut: ["ساخت میانبر دسکتاپ", "Add desktop shortcut"],
  cancel: ["انصراف", "Cancel"], close: ["بستن", "Close"], copy: ["کپی", "Copy"], copied: ["کپی شد", "Copied"], filter: ["فیلتر", "Filter"],
  no_report: ["اینترنتت کجا قطع می‌شود؟", "Where does your connection break?"],
  no_report_meta: ["هنوز اسکنی انجام نشده. یک اسکن کامل حدود یک دقیقه طول می‌کشد.", "No scan yet. A full scan takes about a minute."],
  scanning: ["در حال اندازه‌گیری مسیر", "Measuring the path"],
  scan_start: ["شروع اسکن", "Start scan"], scan_again: ["اسکن دوباره", "Scan again"], scan_stop: ["توقف", "Stop"], scan_options: ["تنظیمات اسکن", "Scan options"],
  scan_stopped: ["اسکن متوقف شد و چیزی ذخیره نشد.", "Scan stopped. Nothing was saved."],
  scan_done: ["اسکن تمام شد و در تاریخچه ذخیره شد.", "Scan finished and saved to history."],
  scan_lost: ["ارتباط با برنامه قطع شد. FilterNet را دوباره باز کن.", "Lost contact with the app. Open FilterNet again."],
  err_scanBusy: ["یک اسکن دیگر در حال اجراست. تا پایان آن صبر کن.", "Another scan is running. Wait for it to finish."],
  region: ["کشور", "Country"], iface: ["کارت شبکه", "Network interface"],
  iface_default: ["پیش‌فرض سیستم", "System default"],
  iface_hint: ["اگر VPN روشن است، کارت شبکه اصلی را انتخاب کن تا خود اینترنت اپراتور سنجیده شود.", "With a VPN on, pick the physical interface to measure your ISP itself."],
  operator: ["نام اپراتور", "ISP name"], operator_hint: ["در تاریخچه، اسکن‌های هر اپراتور جدا دیده می‌شود.", "History groups scans by ISP."],
  quick: ["اسکن سریع", "Quick scan"], nospeed: ["بدون تست سرعت", "Skip speed test"], redact: ["پنهان کردن آی‌پی در گزارش", "Hide IP addresses in the report"],
  rep_open: ["باز کردن گزارش", "Open report"], rep_dl: ["دانلود گزارش", "Download report"], rep_copy: ["کپی خلاصه", "Copy summary"],
  score_of: ["از ۱۰۰", "out of 100"],
  st_you: ["دستگاه تو", "Your device"], st_modem: ["مودم", "Modem"], st_dom: ["شبکه داخلی", "Domestic network"], st_gate: ["فیلتر", "Filter"], st_world: ["اینترنت جهانی", "Global internet"],
  sn_you: ["تو", "You"], sn_modem: ["مودم", "Modem"], sn_dom: ["داخلی", "Domestic"], sn_gate: ["فیلتر", "Filter"], sn_world: ["جهانی", "Global"], failed_short: ["ناموفق", "failed"], u_ms: ["میلی‌ثانیه", "ms"], u_mbps: ["مگابیت", "Mbps"],
  no_loss: ["بدون افت بسته", "no packet loss"], loss: ["{n}٪ افت بسته", "{n}% packet loss"], loss_short: ["{n}٪ افت", "{n}% loss"], not_measured: ["اندازه‌گیری نشد", "not measured"],
  passed_of: ["{a} از {b}", "{a} of {b}"], tricks_pass: ["روش رد شد", "methods pass"], no_answer: ["بدون پاسخ", "no answer"], speed_failed: ["دانلود انجام نشد", "download failed"],
  ms: ["{n} میلی‌ثانیه", "{n} ms"], mbps: ["{n} مگابیت", "{n} Mbps"],
  key_pass: ["رد شد", "Passed"], key_rst: ["اتصال قطع شد (RST)", "Connection reset (RST)"], key_drop: ["بی‌پاسخ ماند", "No answer"],
  cable_label: ["هر رشته یک روش اتصال است: {a} از {b} روش از فیلتر رد شد.", "Each strand is one connection method: {a} of {b} pass the filter."],
  advice: ["تنظیمی که الان جواب می‌دهد", "Settings that work right now"],
  adv_proto: ["پروتکل", "Protocol"], adv_sni: ["SNI برای Reality", "Reality SNI"], adv_frag: ["فرگمنت TLS", "TLS fragment"], adv_dns: ["DNS امن", "Secure DNS"],
  adv_no_frag: ["لازم نیست", "Not needed"],
  use_on_configs: ["بهینه کردن کانفیگ‌ها با این تنظیم", "Tune my configs with this"], use_on_server: ["اعمال روی سرور", "Apply to my server"],
  layers: ["سلامت هر لایه", "Health by layer"],
  l_dns: ["DNS معمولی", "Plain DNS"], l_encrypted_dns: ["DNS رمزشده", "Encrypted DNS"], l_transport: ["UDP و پورت‌ها", "UDP and ports"], l_dpi: ["عبور از DPI", "DPI and TLS"], l_cdn_cloud: ["CDN و سرورهای ابری", "CDN and cloud"], l_speed: ["سرعت و تأخیر", "Speed and latency"],
  tricks: ["کدام روش از فیلتر رد می‌شود", "Which methods get through"],
  g_plain: ["بدون ترفند", "No trick"], g_tcp: ["برش بسته TCP", "Splitting TCP segments"], g_rec: ["برش رکورد TLS", "Splitting TLS records"], g_sni: ["تغییر نام سایت (SNI)", "Altering the SNI"], g_other: ["سایر", "Other"],
  group_result: ["{a} از {b} رد شد", "{a} of {b} pass"],
  f_all: ["همه", "All"], f_ok: ["رد شد", "Passed"], f_rst: ["قطع", "Reset"], f_drop: ["بی‌پاسخ", "No answer"],
  none_here: ["موردی نیست", "None"],
  signs: ["نشانه‌های فیلترینگ", "Signs of filtering"], no_signs: ["نشانه‌ای از فیلترینگ پیدا نشد.", "No sign of filtering was found."],
  findings: ["توضیح", "Explanation"], speed: ["سرعت دانلود", "Download speed"], sp_dom: ["داخل کشور", "Domestic"], sp_intl: ["بین‌الملل", "International"], sp_streams: ["یک اتصال: {a}، چند اتصال: {b}", "one connection: {a}, several: {b}"],
  snis: ["نام‌های مناسب Reality", "Reality SNI candidates"], sni_usable: ["قابل استفاده", "Usable"], sni_blocked: ["مسدود", "Blocked"],
  sites_title: ["چرا این سایت باز نمی‌شود؟", "Why won’t this site open?"],
  sites_sub: ["هر دامنه مرحله‌به‌مرحله از اینترنت خودت آزمایش می‌شود تا معلوم شود فیلتر است، خود سایت سرویس نمی‌دهد، یا مشکل از DNS است.", "Each domain is tested step by step from your own line, to tell filtering apart from a site that refuses you or a DNS problem."],
  sites_label: ["دامنه‌ها", "Domains"], sites_go: ["بررسی کن", "Check"], sites_none: ["یک یا چند دامنه بنویس، مثل instagram.com", "Type one or more domains, such as instagram.com"],
  sites_wait: ["در حال بررسی", "Checking"], sites_max: ["حداکثر ۲۰ دامنه در هر بار", "20 domains at most per check"],
  hop_dns: ["DNS", "DNS"], hop_tcp: ["اتصال", "Connect"], hop_tls: ["رمزنگاری", "TLS"], hop_http: ["پاسخ سایت", "Response"],
  hs_blocked: ["مسدود", "blocked"], hs_failed: ["ناموفق", "failed"], hs_skipped: ["نرسید", "not reached"], hs_spoofed: ["جعلی", "forged"],
  details: ["جزئیات فنی", "Technical details"], d_wire: ["پاسخ DNS روی خط اپراتور", "DNS answer on the ISP line"], d_system: ["پاسخ DNS همین دستگاه", "DNS answer on this device"], d_clean: ["آی‌پی آزمایش‌شده", "IP address tested"], d_tls: ["نتیجه TLS", "TLS result"], d_control: ["همان سرور با نام دیگر", "Same server, other name"], d_modes: ["روش‌هایی که رد شد", "Methods that pass"], d_http: ["کد پاسخ", "Status code"],
  cfg_title: ["بهینه‌سازی و تست کانفیگ", "Tune and test configs"],
  cfg_sub: ["کانفیگ‌ها با نتیجه آخرین اسکن تنظیم می‌شوند. لینک‌ها فقط روی همین دستگاه پردازش می‌شوند.", "Configs are tuned with your latest scan. Links are processed on this device only."],
  cfg_label: ["لینک‌ها، متن Base64، آدرس سابسکریپشن، فایل WireGuard یا JSON", "Links, Base64 text, a subscription URL, a WireGuard file or JSON"],
  cfg_opt: ["بهینه کن", "Tune"], cfg_test: ["فقط تست اتصال", "Only test"], cfg_retest: ["تست اتصال این کانفیگ‌ها", "Test these configs"], cfg_copy_ok: ["کپی کانفیگ‌های سالم", "Copy working configs"],
  cfg_insecure: ["پذیرفتن گواهی نامعتبرِ آدرس سابسکریپشن", "Accept an invalid certificate from the subscription address"],
  insecure: ["پذیرفتن گواهی SSL نامعتبر", "Accept invalid SSL certificates"], cfg_empty: ["اول کانفیگ یا آدرس سابسکریپشن را وارد کن.", "Paste a config or subscription URL first."],
  cfg_count: ["{n} کانفیگ", "{n} configs"], cfg_testing: ["در حال تست، {a} از {b}", "Testing, {a} of {b}"], cfg_tested: ["{a} کانفیگ از {b} تا به سرور می‌رسد.", "{a} of {b} configs reach their server."], cfg_capped: ["فقط {a} کانفیگ اول از {b} تا تست شد.", "Only the first {a} of {b} configs were tested."],
  cfg_tuned: ["{n} کانفیگ بهینه شد.", "{n} configs tuned."], cfg_tuned_file: ["فایل بهینه شد.", "File tuned."], cfg_working: ["در حال بهینه‌سازی", "Tuning"],
  cfg_note: ["این تست مسیر تا سرور را می‌سنجد و وارد حساب نمی‌شود؛ کانفیگ منقضی هم ممکن است سالم دیده شود.", "This tests the path to the server without logging in, so an expired config can still look fine."],
  cfg_out: ["خروجی", "Output"], tab_links: ["لینک‌ها", "Links"], tab_b64: ["Base64", "Base64"], tab_sb: ["sing-box", "sing-box"], tab_xray: ["Xray", "Xray"],
  c_name: ["نام", "Name"], c_type: ["نوع", "Type"], c_server: ["سرور", "Server"], c_result: ["نتیجه", "Result"], c_ping: ["تأخیر", "Latency"], qr: ["QR", "QR"], qr_hint: ["با برنامه گوشی اسکن کن. این کد روی همین دستگاه ساخته شده است.", "Scan it with your phone app. The code was made on this device."], unnamed: ["بی‌نام", "Unnamed"],
  ls_ok: ["در دسترس", "Reachable"], ls_lossy: ["{n}٪ افت بسته", "{n}% packet loss"], ls_needs_fragment: ["فقط با فرگمنت", "Only with fragment"], ls_quota_frozen: ["قفل بعد از ۱ کیلوبایت", "Freezes after ~1 KB"], ls_tls_blocked: ["قطع در TLS", "Cut at TLS"], ls_timeout: ["بی‌پاسخ", "No answer"], ls_refused: ["پورت بسته", "Port closed"], ls_unresolved: ["دامنه پیدا نشد", "Domain not found"], ls_quic_ok: ["QUIC پاسخ داد", "QUIC answered"], ls_quic_silent: ["QUIC بی‌پاسخ", "QUIC silent"], ls_untestable: ["قابل تست نیست", "Can’t be tested"], ls_invalid: ["لینک خراب", "Broken link"],
  srv_title: ["تنظیم سرور و پنل", "Tune a server or panel"], srv_sub: ["اول تغییرات را ببین، بعد اعمال کن. قبل از هر تغییر یک بکاپ ساخته می‌شود.", "See the changes first, then apply. A backup is saved before every change."],
  plan: ["تنظیمات پیشنهادی", "Suggested settings"], plan_source: ["منبع", "Source"], plan_from_scan: ["آخرین اسکن", "Latest scan"], plan_current: ["تنظیم فعلی", "Current settings"],
  plan_sni: ["SNI برای Reality", "Reality SNI"], plan_len: ["طول فرگمنت", "Fragment length"], plan_int: ["فاصله فرگمنت", "Fragment interval"], plan_doh: ["آدرس DNS امن", "Secure DNS address"],
  plan_frag: ["فرگمنت TLS", "TLS fragment"], plan_mux: ["Mux برای خط پرافت", "Mux for lossy lines"], plan_noudp: ["اولویت پایین برای UDP و QUIC", "Rank UDP and QUIC last"], plan_443: ["ترجیح پورت ۴۴۳", "Prefer port 443"], plan_bbr: ["BBR و TCP Fast Open", "BBR and TCP Fast Open"],
  target: ["کجا اعمال شود", "Where to apply"], mode_api: ["پنل", "Panel"], mode_ssh: ["سرور با SSH", "Server over SSH"],
  panel_type: ["نوع پنل", "Panel type"], panel_url: ["آدرس پنل", "Panel address"], panel_backend: ["نام Backend (اختیاری)", "Backend name (optional)"], panel_user: ["نام کاربری", "Username"], panel_pass: ["رمز عبور", "Password"], panel_2fa: ["کد دومرحله‌ای (اختیاری)", "2FA code (optional)"],
  panel_token: ["یا توکن", "Or token"], panel_cookie: ["یا کوکی نشست", "Or session cookie"], panel_key: ["کلید API", "API key"], panel_raw: ["متن JSON", "JSON text"], panel_rebind: ["انتقال اولین Reality به پورت ۴۴۳", "Move the first Reality inbound to port 443"],
  preview: ["پیش‌نمایش تغییرات", "Preview changes"], apply: ["بکاپ و اعمال", "Back up and apply"], working: ["در حال اتصال", "Connecting"],
  preview_ready: ["{n} تغییر آماده است. هنوز چیزی روی سرور عوض نشده.", "{n} changes ready. Nothing on the server has changed yet."], preview_none: ["تغییری لازم نیست.", "No changes needed."], applied: ["تغییرات اعمال شد.", "Changes applied."],
  preview_stale: ["تنظیمات عوض شد. دوباره پیش‌نمایش بگیر.", "Settings changed. Preview again."],
  hiddify_hint: ["هیدیفای از راه API تغییر نمی‌کند. دستورهای زیر را روی سرور اجرا کن.", "Hiddify can’t be changed over its API. Run the commands below on the server."],
  out_diff: ["تغییرات", "Changes"], out_result: ["نتیجه", "Result"], out_script: ["اسکریپت سرور", "Server script"], out_ssh: ["خروجی سرور", "Server output"], copy_json: ["کپی JSON نهایی", "Copy final JSON"],
  ask_apply: ["تغییرات روی این پنل اعمال شود؟", "Apply the changes to this panel?"], ask_apply_b: ["{t}\nیک بکاپ روی همین دستگاه ذخیره می‌شود و هسته پنل دوباره راه می‌افتد؛ اتصال کاربران چند لحظه قطع می‌شود.", "{t}\nA backup is saved on this device and the panel core restarts, so users drop for a moment."],
  ask_ssh: ["تنظیمات روی این سرور اعمال شود؟", "Apply the settings to this server?"], ask_ssh_b: ["{t}\nاسکریپت با دسترسی همین کاربر اجرا می‌شود و قبل از تغییر، بکاپ را در /var/backups سرور می‌گذارد.", "{t}\nThe script runs as this user and saves backups to /var/backups on the server first."],
  ask_roll: ["این بکاپ برگردانده شود؟", "Restore this backup?"], ask_roll_b: ["{t}\nتنظیمات فعلی پنل با این بکاپ جایگزین می‌شود.", "{t}\nThe panel’s current settings are replaced with this backup."], restore: ["برگرداندن", "Restore"], restored: ["بکاپ برگردانده شد.", "Backup restored."], need_login: ["اول آدرس و اطلاعات ورود پنل را در بالا وارد کن.", "Enter the panel address and login above first."],
  ssh_host: ["آدرس سرور", "Server address"], ssh_user: ["کاربر", "User"], ssh_port: ["پورت", "Port"], ssh_key: ["مسیر کلید (اختیاری)", "Key path (optional)"], ssh_need: ["آدرس سرور را وارد کن.", "Enter the server address."],
  vps_sysctl: ["BBR و TCP Fast Open", "BBR and TCP Fast Open"], vps_panels: ["اصلاح پنل‌های نصب‌شده", "Patch installed panels"], vps_restart: ["راه‌اندازی دوباره پنل", "Restart panels"], vps_fastly: ["ثابت کردن نود سالم Fastly", "Pin a healthy Fastly node"],
  vps_dry: ["اجرای آزمایشی", "Dry run"], vps_run: ["اعمال روی سرور", "Apply to server"], vps_gen: ["ساخت اسکریپت", "Create script"], vps_dl: ["دانلود اسکریپت", "Download script"], dry_done: ["اجرای آزمایشی تمام شد. چیزی عوض نشد.", "Dry run finished. Nothing was changed."],
  backups: ["بکاپ‌ها", "Backups"], no_backups: ["هنوز بکاپی نیست. با اولین اعمال تغییرات ساخته می‌شود.", "No backups yet. The first one is made when you apply changes."], b_when: ["زمان", "Time"], b_panel: ["پنل", "Panel"], b_target: ["آدرس", "Address"],
  hist_title: ["روند اینترنت تو", "Your connection over time"], hist_sub: ["هر اسکن ذخیره می‌شود. دو تا را انتخاب کن تا ببینی چه چیزی عوض شده.", "Every scan is saved. Pick two to see what changed."],
  hist_operator: ["اپراتور", "ISP"], all_ops: ["همه اپراتورها", "All ISPs"], no_op: ["بدون نام", "Unnamed"], hist_import: ["افزودن فایل گزارش", "Add report files"], hist_added: ["{n} گزارش اضافه شد.", "{n} reports added."],
  hist_list: ["اسکن‌ها", "Scans"], hist_empty: ["هنوز اسکنی ذخیره نشده است.", "No saved scans yet."], open: ["باز کردن", "Open"], del: ["حذف", "Delete"], ask_del: ["این اسکن حذف شود؟", "Delete this scan?"], ask_del_b: ["{t}\nگزارش از روی این دستگاه پاک می‌شود و برنمی‌گردد.", "{t}\nThe report is removed from this device and can’t be recovered."], deleted: ["اسکن حذف شد.", "Scan deleted."],
  h_when: ["زمان", "Time"], h_result: ["وضعیت", "Status"], h_score: ["امتیاز", "Score"], h_pass: ["روش‌های موفق", "Methods passing"], h_dom: ["داخل", "Domestic"], h_intl: ["بین‌الملل", "International"], no_speed: ["تست نشد", "not tested"],
  cmp_go: ["مقایسه", "Compare"], cmp_pick: ["{n} از ۲ اسکن انتخاب شده", "{n} of 2 scans picked"], cmp_title: ["چه چیزی عوض شد", "What changed"], cmp_before: ["قبل", "Before"], cmp_after: ["بعد", "After"], cmp_delta: ["تغییر", "Change"],
  cmp_added: ["نشانه‌های تازه", "New signs"], cmp_cleared: ["نشانه‌های برطرف‌شده", "Signs that went away"], cmp_gained: ["روش‌هایی که حالا جواب می‌دهد", "Methods that work now"], cmp_lost: ["روش‌هایی که دیگر جواب نمی‌دهد", "Methods that stopped working"], cmp_uneven: ["این دو اسکن تعداد روش یکسانی را آزمایش نکرده‌اند ({a} و {b})؛ بخشی از تفاوت روش‌ها از همین است.", "These scans did not try the same number of methods ({a} and {b}), which explains part of the difference in methods."], cmp_same: ["نشانه‌ها و روش‌های موفق فرقی نکرده‌اند.", "Signs and working methods are the same."],
  chart_score: ["امتیاز سلامت", "Health score"], chart_speed: ["سرعت دانلود (مگابیت بر ثانیه)", "Download speed (Mbps)"], chart_few: ["برای رسم روند، دست‌کم دو اسکن لازم است.", "At least two scans are needed to draw a trend."], chart_mixed: ["نقطه‌ها به هم وصل نیستند چون چند اپراتور با هم نشان داده شده است.", "Points are not joined because several ISPs are shown together."],
  mon_title: ["پایش خودکار", "Automatic monitoring"], mon_every: ["هر", "Every"], mon_start: ["شروع پایش", "Start monitoring"], mon_stop: ["توقف پایش", "Stop monitoring"],
  mon_off: ["تا وقتی برنامه باز است، یک اسکن سریع بدون تست سرعت تکرار می‌شود و تغییر فیلترینگ خبر داده می‌شود.", "While the app is open, a quick scan without the speed test repeats and tells you when filtering changes."],
  mon_running: ["اسکن در حال انجام است.", "Scanning now."], mon_next: ["{n} اسکن انجام شده. اسکن بعدی {t}", "{n} scans done. Next one at {t}"], mon_error: ["اسکن آخر ناموفق بود: {t}", "The last scan failed: {t}"], minutes: ["{n} دقیقه", "{n} minutes"], hours: ["{n} ساعت", "{n} hours"],
  mon_change: ["وضعیت فیلترینگ عوض شد", "Filtering has changed"], score_from_to: ["امتیاز از {a} به {b} رسید", "Score went from {a} to {b}"],
  shortcut_done: ["میانبر ساخته شد: {t}", "Shortcut created: {t}"], failed: ["انجام نشد: {t}", "Failed: {t}"],
};
const STAGES = {
  region: ["آماده‌سازی", "Preparing"], probes: ["بررسی DNS و پروتکل‌ها", "Checking DNS and protocols"], dpi: ["آزمایش ۲۴ روش عبور از فیلتر", "Trying 24 ways past the filter"],
  cloud: ["بررسی CDN و سرورهای ابری", "Checking CDN and cloud servers"], speedtest: ["سنجش سرعت داخلی و بین‌الملل", "Measuring domestic and international speed"], analyze: ["جمع‌بندی", "Summing up"], done: ["پایان", "Done"],
};
const VERDICTS = {
  CLEAN_UNFILTERED_CONNECTION: ["بدون فیلتر", "Unfiltered", "ok"], ISP_CORE_FILTERING_CONFIRMED: ["فیلترینگ فعال", "Filtered", "bad"],
  LOCAL_LINK_OR_SIGNAL_WEAK: ["ضعف مودم یا آنتن", "Weak modem or signal", "warn"], DOMESTIC_BACKBONE_CONGESTED: ["شبکه داخلی شلوغ", "Domestic network congested", "warn"],
  INTERNATIONAL_THROTTLING_SEVERE: ["کندی شدید بین‌الملل", "International link throttled", "bad"],
};
const SIGNS = {
  INLINE_HTTP302_ON_443: ["پاسخ جعلی HTTP روی پورت ۴۴۳", "Forged HTTP redirect on port 443", "bad"],
  ANTI_FRAG_RST_TRAP_ON_CDN: ["تله ضد فرگمنت روی CDN", "Anti-fragment trap on CDNs", "bad"],
  SNI_RESET_INJECTION: ["قطع اتصال با دیدن نام سایت", "Connection cut when the site name is seen", "bad"],
  MID_PATH_RST_TIMING_PROOF: ["بسته قطع از وسط مسیر آمده، نه از سرور", "The reset came from mid-path, not the server", "bad"],
  CASE_SENSITIVE_SNI_DPI: ["فیلتر به حروف بزرگ و کوچک حساس است", "The filter is case sensitive", "ok"],
  TLS12_PARSER_BYPASS: ["TLS 1.2 از فیلتر رد می‌شود", "TLS 1.2 gets past the filter", "ok"],
  SNI_END_SHIFT_BYPASS: ["SNI در انتهای پیام رد می‌شود", "SNI at the end of the message gets through", "ok"],
  QUIC_UDP_BLACKHOLE: ["QUIC مسدود است", "QUIC is blocked", "bad"], UDP_LARGE_PACKET_DROP: ["بسته‌های بزرگ UDP حذف می‌شود", "Large UDP packets are dropped", "bad"],
  DOT_853_HTTP302_INJECTED: ["دستکاری DNS رمزشده روی پورت ۸۵۳", "Encrypted DNS on port 853 is tampered with", "bad"],
  ALL_ENCRYPTED_DNS_BLOCKED: ["همه DNSهای رمزشده مسدود است", "All encrypted DNS is blocked", "bad"], TCP53_CLEAN_BYPASS: ["DNS روی TCP سالم است", "DNS over TCP is clean", "ok"],
  FASTLY_STALL_DETECTED: ["دانلود از Fastly وسط کار قفل می‌شود", "Fastly downloads stall midway", "bad"], ISP_ACCESS_HOP_LOSS_DEGRADATION: ["افت بسته در شبکه خود اپراتور", "Packet loss inside the ISP network", "warn"],
  INTL_UPLOAD_STALL_CHOKE: ["آپلود بین‌الملل خفه می‌شود", "International uploads are choked", "bad"], TCP_SPLIT_2B_BLOCKED_REC_REQUIRED: ["برش TCP کافی نیست؛ رکورد TLS باید بریده شود", "TCP splitting is not enough; split TLS records", "warn"],
  TCP_RST_ON_HTTP: ["قطع اتصال HTTP", "HTTP connections are reset", "bad"], ISP_HTTP_BLOCKPAGE: ["صفحه فیلتر اپراتور تزریق می‌شود", "The ISP injects a block page", "bad"],
};
const MODES = {
  normal: ["اتصال معمولی", "Plain connection"], tls12: ["TLS 1.2", "TLS 1.2"], split_5b: ["برش بعد از ۵ بایت", "Split after 5 bytes"], split_2b: ["تکه‌های ۲ بایتی", "2-byte pieces"],
  rec_hdr_split: ["برش سرآیند رکورد", "Split record header"], hdr_mid_sni: ["برش سرآیند و وسط SNI", "Split header and mid-SNI"], rec_split_2: ["۲ رکورد", "2 records"], rec_split_5: ["۵ رکورد", "5 records"], rec_split_10: ["۱۰ رکورد", "10 records"],
  sni_mixed: ["حروف بزرگ و کوچک", "Mixed-case name"], sni_upper_mixed: ["SNI با حروف بزرگ و کوچک", "Mixed-case SNI"], pad: ["پدینگ قبل از SNI", "Padding before SNI"], sni_end_shift: ["SNI در انتهای پیام", "SNI at the end"], ech: ["ECH GREASE", "ECH GREASE"], clean_sni: ["نام مجاز، مثل Reality", "Allowed name, like Reality"],
};
Object.assign(MODES, {tls12_normal: MODES.tls12, pad_before_sni: MODES.pad, clean_sni_reality: MODES.clean_sni, ech_grease: MODES.ech});
const FAKE = ["دامنه ساختگی", "Made-up domain"];
const PROBES = {
  cloudflare_tls: ["plain", "normal", "cloudflare.com"], synthetic_hetzner_ctrl: ["plain", "normal", "hetzner.com"], x_normal: ["plain", "normal", "x.com"], x_tls12_normal: ["plain", "tls12", "x.com"], do_spaces_normal: ["plain", "normal", "digitaloceanspaces.com"], synthetic_hetzner_404: ["plain", "normal", FAKE, "Hetzner"], synthetic_vultr_404: ["plain", "normal", FAKE, "Vultr"],
  x_split_5b: ["tcp", "split_5b", "x.com"], x_split_2b: ["tcp", "split_2b", "x.com"], do_spaces_split_2b: ["tcp", "split_2b", "digitaloceanspaces.com"], x_rec_hdr_split: ["tcp", "rec_hdr_split", "x.com"], do_spaces_rec_hdr_split: ["tcp", "rec_hdr_split", "digitaloceanspaces.com"], x_hdr_mid_sni: ["tcp", "hdr_mid_sni", "x.com"],
  cf_clean_rec_split_2: ["rec", "rec_split_2", "cloudflare.com"], x_rec_split_2: ["rec", "rec_split_2", "x.com"], do_spaces_rec_split_2: ["rec", "rec_split_2", "digitaloceanspaces.com"], x_rec_split_5: ["rec", "rec_split_5", "x.com"], x_rec_split_10: ["rec", "rec_split_10", "x.com"],
  x_sni_mixed_case: ["sni", "sni_mixed", "x.com"], do_spaces_sni_mixed: ["sni", "sni_mixed", "digitaloceanspaces.com"], x_pad_before_sni: ["sni", "pad", "x.com"], x_sni_end_shift: ["sni", "sni_end_shift", "x.com"], x_ech_grease: ["sni", "ech", "x.com"], x_clean_sni_reality: ["sni", "clean_sni", "x.com"],
};
const PROBE_KEYS = Object.keys(PROBES);
const SITE = {
  OPEN: ["باز است", "Open", "همه مرحله‌ها از اینترنت تو درست جواب داد. اگر در مرورگر باز نمی‌شود، مشکل از مرورگر یا خود دستگاه است.", "Every step worked from your line. If the browser still fails, the cause is on this device."],
  SNI_FILTERED: ["فیلتر است", "Filtered", "سرور در دسترس است، ولی اتصال با دیدن نام سایت قطع می‌شود.", "The server is reachable, but the connection is cut when the site name is seen."],
  INJECTED_PAGE: ["فیلتر است", "Filtered", "به‌جای سایت، یک پاسخ جعلی از وسط مسیر آمد.", "A forged answer came from mid-path instead of the site."],
  TLS_BLOCKED: ["ارتباط امن برقرار نمی‌شود", "Secure connection fails", "اتصال اولیه برقرار شد ولی رمزنگاری با هیچ روشی کامل نشد. احتمالاً کل این آی‌پی محدود شده است.", "The server was reached but no method completed TLS. The whole IP address is probably restricted."],
  IP_UNREACHABLE: ["به سرور سایت نمی‌رسد", "Server unreachable", "هیچ اتصالی به آی‌پی سایت برقرار نشد. یا آی‌پی مسدود است، یا سرور سایت خاموش است؛ با یک اینترنت دیگر هم امتحان کن.", "No connection to the site’s IP address. It is blocked or the server is down; compare from another network."],
  NO_RESPONSE: ["وصل می‌شود ولی جواب نمی‌آید", "Connects, then no answer", "ارتباط امن برقرار شد ولی سایت چیزی نفرستاد. گاهی فیلتر انتقال داده را بعد از اتصال نگه می‌دارد، گاهی هم سایت کند است؛ یک بار دیگر امتحان کن.", "The secure connection was set up but the site sent nothing. Some filters stall the data after connecting, and some sites are just slow; try once more."],
  DNS_ONLY: ["DNS دستکاری شده", "DNS is forged", "آدرس جعلی برمی‌گردد و آدرس واقعی هم پیدا نشد، پس خود سایت آزمایش نشد. یک DNS امن تنظیم کن و دوباره امتحان کن.", "A forged address is returned and the real one was not found, so the site itself was not tested. Set a secure DNS and try again."],
  DNS_POISONED: ["فقط DNS دستکاری شده", "Only DNS is forged", "آدرس جعلی برمی‌گردد ولی خود سایت باز است. با یک DNS امن درست می‌شود.", "A forged address is returned, but the site itself works. A secure DNS fixes it."],
  SITE_REFUSES: ["خود سایت راه نمی‌دهد", "The site refuses you", "سایت در دسترس است ولی درخواست را رد کرد. معمولاً یعنی به کشور تو سرویس نمی‌دهد، یا این ابزار را ربات تشخیص داده است.", "The site was reached but refused the request. It usually does not serve your country, or took this tool for a bot."],
  CERT_INVALID: ["گواهی سایت معتبر نیست", "Invalid certificate", "سایت جواب داد ولی گواهی آن تأیید نشد. در این سایت رمز وارد نکن.", "The site answered, but its certificate could not be verified. Don’t enter passwords there."],
  NO_ADDRESS: ["آدرسی پیدا نشد", "No address found", "هیچ DNSی برای این دامنه آدرس نداد. املای دامنه را بررسی کن.", "No DNS server has an address for this domain. Check the spelling."],
  INVALID_DOMAIN: ["دامنه درست نیست", "Not a valid domain", "دامنه را به این شکل بنویس: example.com", "Write it like this: example.com"],
  CANCELED: ["نیمه‌کاره ماند", "Not finished", "زمان بررسی تمام شد. این دامنه را تنها امتحان کن.", "Time ran out. Try this domain on its own."],
};
const SITE_DNS_ALSO = ["DNS هم دستکاری شده است.", "DNS is forged as well."];
const SITE_BYPASS = ["با فرگمنت TLS باز می‌شود.", "It opens with a TLS fragment."];
const REGIONS = {ir: ["ایران", "Iran"], global: ["جهانی", "Global"], cn: ["چین", "China"], ru: ["روسیه", "Russia"], tr: ["ترکیه", "Turkey"], af: ["افغانستان", "Afghanistan"], id: ["اندونزی", "Indonesia"], br: ["برزیل", "Brazil"]};
const PICKS = ["instagram.com", "youtube.com", "telegram.org", "x.com", "github.com", "chatgpt.com"];

let LANG = document.documentElement.lang === "en" ? "en" : "fa";
const pick = pair => pair[LANG === "fa" ? 0 : 1];
function t(key, vars) {
  let s = TEXT[key] ? pick(TEXT[key]) : key;
  for (const k in vars || {}) s = s.replace("{" + k + "}", vars[k]);
  return s;
}
const num = (v, d) => new Intl.NumberFormat(LANG === "fa" ? "fa-IR" : "en-US", {maximumFractionDigits: d == null ? 0 : d}).format(Number(v) || 0).replace(/\u2212/g, "-");
const signed = (v, d) => (v > 0 ? "+" : "") + num(v, d);
const ms = v => t("ms", {n: num(v, v < 10 ? 1 : 0)});
const rtlText = x => LANG === "fa" ? "\u2067" + x + "\u2069" : x;
const mbps = v => t("mbps", {n: num(v, v < 1 ? 2 : v < 100 ? 1 : 0)});
const dateFmt = opts => new Intl.DateTimeFormat(LANG === "fa" ? "fa-IR-u-ca-persian" : "en-GB", opts);
function when(iso, short) {
  const d = new Date(iso);
  if (isNaN(d)) return "";
  return dateFmt(short ? {month: "short", day: "numeric"} : {month: "long", day: "numeric", hour: "2-digit", minute: "2-digit"}).format(d);
}

const SVGNS = "http://www.w3.org/2000/svg";
function put(el, kids) {
  for (const k of kids.flat(3)) if (k != null && k !== false) el.append(k);
  return el;
}
function h(tag, attrs, ...kids) {
  const el = document.createElement(tag);
  for (const k in attrs || {}) {
    const v = attrs[k];
    if (v == null || v === false) continue;
    if (k.startsWith("on")) el.addEventListener(k.slice(2), v);
    else if (k === "class") el.className = v;
    else el.setAttribute(k, v === true ? "" : v);
  }
  return put(el, kids);
}
function s(tag, attrs, ...kids) {
  const el = document.createElementNS(SVGNS, tag);
  for (const k in attrs || {}) if (attrs[k] != null) el.setAttribute(k, attrs[k]);
  return put(el, kids);
}
const fill = (el, ...kids) => { el.replaceChildren(); return put(el, kids); };
const ltr = text => h("bdi", {dir: "ltr"}, String(text));
const MARKS = {ok: "M2 8l4 4 7-9", bad: "M3 3l9 9M12 3l-9 9", warn: "M7.5 2v7M7.5 13v.01", none: "M3 7.5h9"};
const mark = kind => s("svg", {class: "mark " + kind, viewBox: "0 0 15 15", "aria-hidden": "true"}, s("path", {d: MARKS[kind]}));
const state = (kind, text) => h("span", {class: "state"}, mark(kind), text);
function mixed(text) {
  if (LANG !== "fa") return [String(text)];
  return String(text).split(/((?:https?:\/\/)?[A-Za-z](?:[\w./:+=-]|,(?=\w))*(?: [A-Za-z0-9](?:[\w./:+=-]|,(?=\w))*)*|\d(?:[\w./:-]|,(?=\d))*(?:\s?(?:Mbps|KB|MB|ms|%))?)/)
    .filter(Boolean).map((p, i) => /^[A-Za-z\d]/.test(p) ? h("bdi", {dir: "ltr", style: "font-family:inherit;font-size:inherit"}, p) : p);
}

let toastTimer;
function toast(text) {
  const el = $("toast");
  el.textContent = text;
  el.classList.add("show");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => el.classList.remove("show"), 3600);
}
const fail = e => toast(t("failed", {t: explain(e)}));
function explain(e) {
  const m = e && e.message ? e.message : String(e);
  if (m.includes("scan is already running")) return t("err_scanBusy");
  if (m === "Failed to fetch" || m.includes("NetworkError")) return t("scan_lost");
  return m;
}
async function copy(text) {
  try { await navigator.clipboard.writeText(text); }
  catch (_) {
    const ta = h("textarea", {style: "position:fixed;opacity:0"});
    ta.value = text;
    document.body.append(ta);
    ta.select();
    document.execCommand("copy");
    ta.remove();
  }
  toast(t("copied"));
}
function ask(title, body, yes) {
  $("ask-title").textContent = title;
  fill($("ask-body"), body.split("\n").map((l, i) => i ? [h("br"), l] : h("bdi", {dir: "auto"}, l)));
  $("ask-yes").textContent = yes;
  const dlg = $("ask");
  dlg.returnValue = "no";
  dlg.showModal();
  return new Promise(done => dlg.addEventListener("close", () => done(dlg.returnValue === "yes"), {once: true}));
}
function tip(ev, ...kids) {
  const el = $("tip");
  if (!ev) { el.hidden = true; return; }
  fill(el, kids);
  el.hidden = false;
  const r = el.getBoundingClientRect();
  el.style.left = Math.max(8, Math.min(innerWidth - r.width - 8, ev.clientX - r.width / 2)) + "px";
  el.style.top = (ev.clientY - r.height - 14 < 8 ? ev.clientY + 18 : ev.clientY - r.height - 14) + "px";
}
function download(name, text) {
  const a = h("a", {href: URL.createObjectURL(new Blob([text])), download: name});
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
}
function segment(el, items, current, onPick) {
  fill(el, items.map(([id, label]) => h("button", {type: "button", "aria-pressed": String(id === current), onclick: () => onPick(id)}, label)));
}

async function post(path, body, raw) {
  const r = await fetch(path, {method: body === undefined ? "GET" : "POST", headers: {"X-FilterNet-Token": TOKEN, "Content-Type": "application/json"}, body: body === undefined ? undefined : JSON.stringify(body)});
  if (raw && r.ok) return r;
  const data = await r.json().catch(() => ({}));
  if (!r.ok || data.ok === false) throw Object.assign(new Error(data.error || "HTTP " + r.status), {data});
  return data;
}
async function stream(path, body, onLine) {
  const reader = (await post(path, body, true)).body.pipeThrough(new TextDecoderStream()).getReader();
  let buf = "";
  for (;;) {
    const {value, done} = await reader.read();
    if (done) break;
    buf += value;
    let i;
    while ((i = buf.indexOf("\n")) >= 0) {
      const line = buf.slice(0, i).trim();
      buf = buf.slice(i + 1);
      if (line) onLine(JSON.parse(line));
    }
  }
}

const S = {report: null, plan: null, history: [], backups: [], presets: [], settings: {scan: {}}, monitor: {events: []}, ifaces: [], busy: false, livePct: 0, liveDPI: null, filter: "all", picked: [], op: null, cmp: null, sites: [], links: [], bundle: null, tab: "links", mode: "api", preview: null, seenEvent: null};

const outcomeOf = r => r.ok ? "ok" : /RST|RAW_HTTP/.test(r.outcome || "") ? "rst" : "drop";
function probeList(dpi) {
  const keys = Object.keys(dpi || {});
  const known = PROBE_KEYS.filter(k => k in dpi);
  const rest = keys.filter(k => !PROBES[k]).sort();
  return known.concat(rest).map(key => {
    const [group, mode, target, on] = PROBES[key] || ["other", key, ""];
    return {key, group, res: dpi[key], out: outcomeOf(dpi[key]),
      name: MODES[mode] ? pick(MODES[mode]) : key,
      target: Array.isArray(target) ? pick(target) : target, on};
  });
}
const probeTarget = p => Array.isArray(PROBES[p.key] && PROBES[p.key][2]) ? [p.target, " (", ltr(p.on), ")"] : ltr(p.target);
const probeTime = p => p.res.tls_ms > 0 ? ms(p.res.tls_ms) : p.res.tcp_ms > 0 ? ms(p.res.tcp_ms) : "";
const probeMark = {ok: "ok", rst: "bad", drop: "warn"};
const evasionName = k => MODES[k] ? pick(MODES[k]) : PROBES[k] ? pick(MODES[PROBES[k][1]]) : k;
const cleared = code => sign(code, "ok");
function sign(code, kind) {
  const e = SIGNS[code] || (code.startsWith("ISP_HTTP_BLOCKPAGE") ? SIGNS.ISP_HTTP_BLOCKPAGE : null);
  return h("li", null, mark(typeof kind === "string" ? kind : e ? e[2] : "warn"), h("span", null, e ? pick(e) : code), h("small", {class: "mono"}, code));
}
const verdictState = code => { const v = VERDICTS[code]; return v ? state(v[2], pick(v)) : state("none", code || ""); };
const tone = v => v >= 75 ? "ok" : v >= 45 ? "warn" : "bad";

const STOPS = [["you", .035], ["modem", .2], ["dom", .42], ["gate", .665], ["world", .965]];
function tierText(tier) {
  if (!tier || tier.not_measured || !tier.sent || !tier.target || /^not measured/i.test(tier.target)) return null;
  const loss = Number(tier.loss_pct) || 0;
  return {ms: tier.received || tier.ok ? ms(tier.median_ms) : t("no_answer"), raw: tier.received || tier.ok ? tier.median_ms : null, lossy: loss > 0, loss: loss > 0 ? t("loss", {n: num(loss)}) : t("no_loss")};
}
function renderCable(reveal) {
  const box = $("cable"), svg = $("cable-svg");
  const W = box.clientWidth, H = svg.clientHeight || 250;
  if (!W) return;
  const rtl = LANG === "fa", narrow = W < 520;
  const X = f => (rtl ? 1 - f : f) * W;
  const live = S.busy;
  const rep = live ? null : S.report;
  const dpi = live ? S.liveDPI : rep && rep.dpi;
  const probes = dpi ? probeList(dpi) : [];
  const n = probes.length || 24;
  const tight = 3, wide = Math.min(9, (H - 16) / n);
  const y = (i, count, gap) => H / 2 + (i - (count - 1) / 2) * gap;
  const link = (x1, y1, x2, y2) => ("C" + ((x1 + x2) / 2) + " " + y1 + " " + ((x1 + x2) / 2) + " " + y2 + " " + x2 + " " + y2);
  const [xYou, xModem, xDom, xGate, xWorld] = STOPS.map(p => X(p[1]));
  const dir = rtl ? -1 : 1;
  const wall = xGate - dir * 5;
  const passing = probes.filter(p => p.out === "ok");
  svg.setAttribute("viewBox", ("0 0 " + W + " " + H));
  const back = s("g"), marks = s("g"), hits = s("g");
  for (let i = 0; i < n; i++) {
    const p = probes[i];
    const y0 = y(i, n, tight), y1 = y(i, n, wide);
    const id = "s" + i;
    const near = ("M" + xYou + " " + y0 + "H" + xDom + link(xDom, y0, wall, y1));
    back.append(s("path", {class: "strand " + (rep || p ? "dom " : "") + id, d: near}));
    let whole = near;
    if (p && p.out === "ok") {
      const far = ("M" + wall + " " + y1 + "H" + (xGate + dir * 5) + (link(xGate + dir * 5, y1, xWorld, y(passing.indexOf(p), passing.length, tight))));
      const path = s("path", {class: "strand intl " + id, d: far});
      back.append(path);
      whole += far;
      if (reveal) path.style.setProperty("--len", Math.ceil(Math.abs(xWorld - xGate) * 1.25));
    } else if (p) {
      marks.append(s("rect", {class: "brick", x: xGate - 4, y: y1 - wide / 2 + .5, width: 8, height: Math.max(2, wide - 1)}));
      marks.append(p.out === "rst"
        ? s("path", {class: "end-rst " + id, d: ("M" + (wall - dir * 2) + " " + (y1 - 2.4) + "v4.8")})
        : s("circle", {class: "end-drop " + id, cx: wall - dir * 4, cy: y1, r: 3}));
    } else if (!live) {
      back.append(s("path", {class: "strand", d: ("M" + wall + " " + y1 + link(wall, y1, xWorld, y0))}));
    }
    if (p) {
      const hit = s("path", {class: "hit", d: whole});
      hit.addEventListener("pointermove", ev => { focusStrand(id, p.key); tip(ev, h("b", null, p.name), probeTarget(p), h("br"), t("key_" + (p.out === "ok" ? "pass" : p.out)), probeTime(p) && [LANG === "fa" ? "، " : ", ", probeTime(p)]); });
      hit.addEventListener("pointerleave", () => { focusStrand(null); tip(null); });
      hits.append(hit);
    }
  }
  const clampH = (n - 1) * tight + 18;
  for (const x of [xModem, xDom]) marks.append(s("rect", {class: "clamp", x: x - 6, y: (H - clampH) / 2, width: 12, height: clampH, rx: 3}));
  if (live) {
    const reach = S.livePct >= 46 ? xWorld : S.livePct >= 12 ? wall : xModem;
    for (let i = 1; i < n; i += 3) {
      const y0 = y(i, n, tight), y1 = y(i, n, wide), p = probes[i];
      const end = p && p.out !== "ok" ? wall : reach;
      let d = ("M" + xYou + " " + y0);
      if (end === xModem) d += ("H" + xModem);
      else d += ("H" + xDom + link(xDom, y0, wall, y1)) + (end === xWorld && p ? ("H" + (xGate + dir * 5) + (link(xGate + dir * 5, y1, xWorld, y(passing.indexOf(p), passing.length, tight)))) : "");
      hits.append(s("path", {class: "pulse", d, style: ("animation-delay:-" + ((i * 137) % 1500) + "ms")}));
    }
  }
  svg.replaceChildren(back, marks, hits);
  box.classList.toggle("reveal", !!reveal);
  svg.setAttribute("aria-label", probes.length ? t("cable_label", {a: num(passing.length), b: num(n)}) : t("no_report"));

  const spot = ([key, f], ...kids) => {
    const el = h("div", {class: f < .1 ? (rtl ? "edge-r" : "edge-l") : f > .9 ? (rtl ? "edge-l" : "edge-r") : ""}, kids);
    el.style.left = X(f) + "px";
    return el;
  };
  fill($("st-top"), STOPS.map(p => spot(p, h("b", null, t((narrow ? "sn_" : "st_") + p[0])))));
  const st = rep && rep.speedtest || {};
  const speed = side => side && side.provider ? side : null;
  const cell = (tier, side) => {
    const x = tierText(tier), works = side && side.download_mbps > 0;
    if (!x && !side) return [h("span", null, t("not_measured"))];
    if (narrow) {
      const [v, unit] = works ? [num(side.download_mbps, side.download_mbps < 100 ? 1 : 0), t("u_mbps")] : side ? [t("failed_short"), ""] : x.raw != null ? [num(x.raw, x.raw < 10 ? 1 : 0), t("u_ms")] : [x.ms, ""];
      return [h("strong", null, v), h("span", null, unit), x && x.lossy && h("span", null, t("loss_short", {n: num(tier.loss_pct)}))];
    }
    const sp = side && (works ? mbps(side.download_mbps) : t("speed_failed"));
    return [h("strong", null, sp || x.ms), x && h("span", null, x.loss), sp && x && h("span", null, x.ms)];
  };
  fill($("st-bottom"), !rep && !probes.length ? [] : [
    rep && spot(STOPS[1], cell(st.local_gateway)), rep && spot(STOPS[2], cell(st.domestic_tier, speed(st.domestic))),
    probes.length > 0 && spot(STOPS[3], h("strong", null, t("passed_of", {a: num(passing.length), b: num(n)})), h("span", null, t("tricks_pass"))),
    rep && spot(STOPS[4], cell(st.foreign_tier, speed(st.international))),
  ]);
  fill($("cable-key"), probes.length > 0 && [["pass", "ok"], ["rst", "rst"], ["drop", "drop"]].map(([k, o]) =>
    h("li", null, h("i", {class: "k-" + k}), t("key_" + k), " ", num(probes.filter(p => p.out === o).length))));
  $("cable-key").hidden = !probes.length;
}
function focusStrand(id, key) {
  $("cable").classList.toggle("focus", !!id);
  $$(".on", $("cable-svg")).forEach(e => e.classList.remove("on"));
  if (id) $$("." + id, $("cable-svg")).forEach(e => e.classList.add("on"));
  $$(".trick").forEach(e => e.classList.toggle("hot", !!key && e.dataset.key === key));
}

function meter(label, value, max, color, right, note) {
  const bar = h("div", {class: "fill"});
  bar.style.width = Math.max(value > 0 ? 1.5 : 0, Math.min(100, value / max * 100)) + "%";
  bar.style.background = color;
  return h("div", {class: "meter"}, h("b", null, label), h("span", null, right), h("div", {class: "track"}, bar), note && h("small", null, note));
}
function renderStatus(reveal) {
  const rep = S.report, sum = rep && rep.summary;
  const show = !!sum && !S.busy;
  $("report-body").hidden = !show;
  $("score").hidden = !show;
  $$("[data-needs-report]").forEach(b => { b.hidden = !show; });
  $("scan-start").hidden = S.busy;
  $("scan-stop").hidden = !S.busy;
  $("scan-start").textContent = t(sum ? "scan_again" : "scan_start");
  if (S.busy) {
    $("headline").textContent = t("scanning");
    $("rep-meta").textContent = "";
  } else if (!sum) {
    $("headline").textContent = t("no_report");
    $("rep-meta").textContent = t("no_report_meta");
  } else {
    $("headline").textContent = (LANG === "fa" ? sum.headline_fa : sum.headline_en) || sum.root_cause_verdict;
    fill($("rep-meta"), [rep.operator_label, LANG === "fa" ? rep.region_label_fa : rep.region_label_en, when(rep.generated_at_utc)].filter(Boolean).map((x, i) => [i ? (LANG === "fa" ? "، " : ", ") : "", h("bdi", null, x)]));
    $("score-num").textContent = num(sum.health_score);
    $("score-of").textContent = t("score_of");
  }
  renderCable(reveal);
  if (!show) return;

  const frag = sum.recommended_fragment && sum.recommended_fragment !== "none" ? sum.recommended_fragment : "";
  const line = (key, value, text) => h("div", null, h("dt", null, t(key)), h("dd", null, value ? ltr(value) : text), value ? h("button", {type: "button", class: "btn", onclick: () => copy(value)}, t("copy")) : h("span"));
  fill($("advice"), line("adv_proto", (sum.recommended_protocols || []).join(", ")), line("adv_sni", sum.recommended_reality_sni || "cloudflare.com"), line("adv_frag", frag, t("adv_no_frag")), line("adv_dns", sum.recommended_dns));
  fill($("layers"), Object.entries(sum.layer_scores || {}).map(([k, v]) => meter(t("l_" + k), v, 100, ("var(--" + tone(v) + ")"), num(v))));

  const st = rep.speedtest || {}, dom = st.domestic || {}, intl = st.international || {};
  const top = Math.max(1, dom.download_mbps || 0, intl.download_mbps || 0);
  const side = (label, x, color) => {
    if (!x.provider) return meter(label, 0, 1, color, t("not_measured"));
    const ok = x.download_mbps > 0;
    return meter(label, x.download_mbps, top, color, ok ? mbps(x.download_mbps) : t("speed_failed"),
      [ltr(x.provider), ok && [LANG === "fa" ? "، " : ", ", t("sp_streams", {a: num(x.single_stream_mbps, 1), b: num(x.multi_stream_mbps, 1)})]]);
  };
  fill($("speeds"), side(t("sp_dom"), dom, "var(--dom)"), side(t("sp_intl"), intl, "var(--intl)"));
  const snis = (rep.protocols && rep.protocols.reality_snis) || [];
  fill($("snis"), h("tbody", null, snis.map(x => h("tr", null, h("td", null, ltr(x.sni)), h("td", null, state(x.ok ? "ok" : "bad", t(x.ok ? "sni_usable" : "sni_blocked"))), h("td", {class: "end"}, x.ok ? ms(x.rtt_ms) : "")))));
  const tags = sum.dpi_fingerprint || [];
  fill($("signs"), tags.length ? tags.map(sign) : h("li", null, mark("ok"), t("no_signs")));
  fill($("findings"), ((LANG === "fa" ? sum.findings_fa : sum.findings_en) || []).map(f => h("li", null, mixed(f))));
  renderTricks();
}
function renderTricks() {
  const all = probeList(S.report.dpi);
  const count = o => all.filter(p => p.out === o).length;
  segment($("probe-filter"), [["all", t("f_all") + " " + num(all.length)], ["ok", t("f_ok") + " " + num(count("ok"))], ["rst", t("f_rst") + " " + num(count("rst"))], ["drop", t("f_drop") + " " + num(count("drop"))]], S.filter, f => { S.filter = f; renderTricks(); });
  fill($("tricks"), ["plain", "tcp", "rec", "sni", "other"].map(g => {
    const group = all.filter(p => p.group === g);
    if (!group.length) return null;
    const shown = group.filter(p => S.filter === "all" || p.out === S.filter);
    return h("div", null, h("header", null, h("h3", null, t("g_" + g)), h("p", null, t("group_result", {a: num(group.filter(p => p.out === "ok").length), b: num(group.length)}))),
      shown.length ? shown.map(p => h("div", {class: "trick", "data-key": p.key, title: p.key + ": " + (p.res.outcome || "")}, mark(probeMark[p.out]), h("span", null, p.name), h("small", null, probeTarget(p)), h("em", null, probeTime(p), h("span", {class: "sr"}, " " + t("f_" + p.out))))) : h("p", {class: "empty"}, t("none_here")));
  }));
}

let source = null;
function scanSettings() {
  return {region: $("scan-region").value, iface: $("scan-iface").value, operator: $("scan-operator").value.trim(), quick: $("scan-quick").checked, nospeed: $("scan-nospeed").checked, show_ip: !$("scan-redact").checked};
}
function scanLine(text, err) {
  $("scan-line").textContent = text;
  $("scan-line").classList.toggle("err", !!err);
}
function endScan() {
  if (source) source.close();
  source = null;
  S.busy = false;
  S.liveDPI = null;
  $("scan-bar").hidden = true;
}
function startScan() {
  if (S.busy) return;
  const c = scanSettings();
  saveSettings({scan: c});
  S.busy = true;
  S.livePct = 0;
  S.liveDPI = null;
  $("scan-bar").hidden = false;
  $("scan-opts").hidden = true;
  $("scan-opts-btn").setAttribute("aria-expanded", "false");
  $("scan-bar").value = 2;
  scanLine(pick(STAGES.region));
  renderStatus();
  const q = new URLSearchParams({token: TOKEN, lang: LANG, region: c.region, iface: c.iface, operator: c.operator, quick: c.quick ? 1 : 0, nospeed: c.nospeed ? 1 : 0, redact: c.show_ip ? 0 : 1});
  source = new EventSource("/api/scan/stream?" + q);
  source.addEventListener("progress", ev => {
    const p = JSON.parse(ev.data);
    S.livePct = p.percent;
    $("scan-bar").value = Math.max(2, p.percent);
    scanLine(STAGES[p.stage] ? pick(STAGES[p.stage]) : p.detail);
    renderCable();
  });
  source.addEventListener("partial", ev => { S.liveDPI = JSON.parse(ev.data).dpi; renderCable(); });
  source.addEventListener("done", ev => {
    const d = JSON.parse(ev.data);
    endScan();
    Object.assign(S, {report: d.report, plan: d.plan, history: d.history || S.history, op: null});
    scanLine(t("scan_done"));
    renderStatus(true);
    renderPlan();
    renderHistory();
  });
  source.addEventListener("error", ev => {
    if (!source) return;
    let msg = t("scan_lost");
    try { if (ev.data) msg = explain(new Error(JSON.parse(ev.data).error)); } catch (_) {}
    endScan();
    scanLine(msg, true);
    renderStatus();
  });
}
async function stopScan() {
  endScan();
  await post("/api/scan/cancel", {}).catch(() => {});
  scanLine(t("scan_stopped"));
  renderStatus();
}

function renderSites() {
  fill($("site-results"), S.sites.map(({input, res}) => {
    if (!res) return h("article", {class: "site wait"}, h("h2", null, input), h("div"), h("p", null, t("sites_wait")));
    const v = SITE[res.verdict === "DNS_POISONED" && !res.clean_ip ? "DNS_ONLY" : res.verdict] || SITE.CANCELED;
    const fa = LANG === "fa" ? 0 : 1;
    const modes = res.working_modes || [];
    const extra = [];
    if (res.dns_poisoned && !["DNS_POISONED", "NO_ADDRESS"].includes(res.verdict)) extra.push(pick(SITE_DNS_ALSO));
    if (modes.some(m => m.startsWith("rec_split"))) extra.push(pick(SITE_BYPASS));
    const fact = (k, val) => val ? [h("dt", null, t(k)), h("dd", null, val)] : null;
    const kind = res.verdict === "OPEN" ? "ok" : ["SITE_REFUSES", "NO_ADDRESS", "INVALID_DOMAIN", "CANCELED", "DNS_POISONED", "NO_RESPONSE", "IP_UNREACHABLE"].includes(res.verdict) ? "warn" : "bad";
    return h("article", {class: "site"}, h("h2", null, res.host || res.input),
      h("div", {class: "hops"}, (res.steps || []).map(x => h("div", {class: "hop " + x.state}, h("i"), t("hop_" + x.key),
        h("small", null, x.state === "ok" ? (x.ms ? ms(x.ms) : "") : x.key === "http" && res.http_status ? num(res.http_status) : x.key === "dns" && x.state === "blocked" ? t("hs_spoofed") : t("hs_" + x.state))))),
      h("p", {class: "say"}, state(kind, v[fa])), h("p", {class: "why"}, [v[2 + fa], ...extra].join(" ")),
      res.steps && h("details", null, h("summary", null, t("details")), h("dl", {class: "facts"},
        fact("d_wire", res.wire_verdict && ltr(res.wire_verdict)), fact("d_system", res.system_ips && ltr(res.system_ips.join(", "))), fact("d_clean", res.clean_ip && ltr(res.clean_ip + " (" + res.clean_ip_source + ")")),
        res.steps.filter(x => x.key === "tls" && x.outcome).map(x => fact("d_tls", ltr(x.outcome))), fact("d_control", res.control_outcome && ltr(res.control_outcome)),
        fact("d_modes", modes.map(evasionName).join(LANG === "fa" ? "، " : ", ")), fact("d_http", res.http_status && num(res.http_status)))));
  }));
}
async function checkSites(list) {
  const domains = [...new Set(list.map(x => x.trim()).filter(Boolean))];
  if (!domains.length) return toast(t("sites_none"));
  if (domains.length > 20) return toast(t("sites_max"));
  S.sites = domains.map(input => ({input, res: null}));
  $("site-go").disabled = true;
  renderSites();
  try {
    await stream("/api/site/check", {domains, iface: $("scan-iface").value}, m => { S.sites[m.index].res = m.result; renderSites(); });
  } catch (e) { S.sites = S.sites.filter(x => x.res); renderSites(); fail(e); }
  $("site-go").disabled = false;
}

const LINK_KIND = {ok: "ok", lossy: "warn", needs_fragment: "warn", quic_ok: "ok", quota_frozen: "bad", tls_blocked: "bad", timeout: "bad", refused: "bad", unresolved: "bad", invalid: "bad", quic_silent: "warn", untestable: "none"};
const LINK_RANK = ["ok", "quic_ok", "lossy", "needs_fragment", "quic_silent", "untestable", "quota_frozen", "tls_blocked", "refused", "timeout", "unresolved", "invalid"];
const usable = l => l.res && ["ok", "quic_ok", "lossy", "needs_fragment"].includes(l.res.status);
function cfgLine(text, err) { $("cfg-line").textContent = text; $("cfg-line").classList.toggle("err", !!err); }
function renderLinks() {
  $("cfg-list").hidden = !S.links.length;
  $("cfg-count").textContent = t("cfg_count", {n: num(S.links.length)});
  $("cfg-copy-ok").hidden = !S.links.some(usable);
  fill($("cfg-table"), h("thead", null, h("tr", null, ["c_name", "c_type", "c_server", "c_result", "c_ping"].map(k => h("th", null, t(k))), h("th", null, h("span", {class: "sr"}, t("copy"))))),
    h("tbody", null, S.links.map(l => {
      const ep = l.ep || {};
      const type = [ep.protocol, ep.transport, ep.security].filter(Boolean).join(" ");
      return h("tr", null, h("td", {class: "clip"}, h("bdi", null, ep.name || t("unnamed"))), h("td", {class: "n"}, ltr(type)), h("td", {class: "clip"}, ltr(ep.port ? (ep.host && ep.host.includes(":") ? "[" + ep.host + "]" : ep.host || "") + ":" + ep.port : ep.host || "")),
        h("td", null, l.res ? state(LINK_KIND[l.res.status], t("ls_" + l.res.status, {n: num(l.res.loss_pct)})) : l.wait ? h("span", {class: "note"}, "…") : ""),
        h("td", {class: "n"}, l.res && l.res.tcp_ms > 0 ? ms(l.res.tcp_ms) : ""),
        h("td", {class: "end"}, h("button", {type: "button", class: "btn", onclick: () => showQR(l)}, t("qr")), " ", h("button", {type: "button", class: "btn", onclick: () => copy(l.link)}, t("copy"))));
    })));
}
function renderOutput() {
  const b = S.bundle;
  $("cfg-out").hidden = !b;
  if (!b) return;
  const tabs = [["links", t("tab_links"), b.optimized_text], ["b64", t("tab_b64"), b.optimized_base64], ["sb", t("tab_sb"), b.hiddify_singbox_json], ["xray", t("tab_xray"), b.xray_client_json]].filter(x => x[2]);
  if (!tabs.some(x => x[0] === S.tab)) S.tab = "links";
  $("cfg-tabs").hidden = tabs.length < 2;
  segment($("cfg-tabs"), tabs, S.tab, id => { S.tab = id; renderOutput(); });
  $("cfg-code").textContent = tabs.find(x => x[0] === S.tab)[2];
  fill($("cfg-changes"), (b.changes || []).map(c => h("li", null, c)));
}
async function tune() {
  const input = $("cfg-input").value.trim();
  if (!input) return cfgLine(t("cfg_empty"), true);
  $("cfg-opt").disabled = true;
  cfgLine(t("cfg_working"));
  try {
    const r = await post("/api/sub/optimize", {input, insecure_tls: $("cfg-insecure").checked, plan: collectPlan()});
    S.bundle = r.bundle;
    S.links = (r.bundle.optimized_links || []).map((link, i) => ({link, ep: r.endpoints[i]}));
    cfgLine(S.links.length ? t("cfg_tuned", {n: num(S.links.length)}) : t("cfg_tuned_file"));
    renderLinks();
    renderOutput();
  } catch (e) { cfgLine(explain(e), true); }
  $("cfg-opt").disabled = false;
}
async function testLinks(links) {
  const input = $("cfg-input").value.trim();
  if (!links && !input) return cfgLine(t("cfg_empty"), true);
  const buttons = [$("cfg-test"), $("cfg-retest"), $("cfg-opt")];
  buttons.forEach(b => { b.disabled = true; });
  let done = 0, total = 0, batch = [];
  cfgLine(t("working"));
  try {
    await stream("/api/links/test", links ? {links, iface: $("scan-iface").value} : {input, iface: $("scan-iface").value, insecure_tls: $("cfg-insecure").checked}, m => {
      if (m.links) {
        total = m.total;
        batch = m.links.map(x => ({link: x.link, ep: x.endpoint, wait: true}));
        if (!links) { S.bundle = null; renderOutput(); }
        S.links = batch.concat(links ? S.links.slice(batch.length) : []);
      } else {
        Object.assign(batch[m.result.index], {res: m.result, wait: false});
        done++;
      }
      cfgLine(t("cfg_testing", {a: num(done), b: num(batch.length)}));
      renderLinks();
    });
    S.links.sort((a, b) => (a.res ? LINK_RANK.indexOf(a.res.status) : 99) - (b.res ? LINK_RANK.indexOf(b.res.status) : 99) || (a.res && b.res ? (a.res.tcp_ms || 9e9) - (b.res.tcp_ms || 9e9) : 0));
    cfgLine(t("cfg_tested", {a: num(batch.filter(usable).length), b: num(batch.length)}) + (total > batch.length ? " " + t("cfg_capped", {a: num(batch.length), b: num(total)}) : ""));
  } catch (e) { cfgLine(explain(e), true); }
  S.links.forEach(l => { l.wait = false; });
  renderLinks();
  buttons.forEach(b => { b.disabled = false; });
}
async function showQR(l) {
  try {
    const {rows} = await post("/api/qr", {text: l.link});
    const n = rows.length + 8;
    let d = "";
    rows.forEach((row, r) => { for (const m of row.matchAll(/1+/g)) d += ("M" + (m.index + 4) + " " + (r + 4) + "h" + (m[0].length) + "v1h-" + (m[0].length) + "z"); });
    $("qr-svg").setAttribute("viewBox", ("0 0 " + n + " " + n));
    $("qr-svg").setAttribute("shape-rendering", "crispEdges");
    $("qr-svg").replaceChildren(s("path", {d, fill: "#000"}));
    $("qr-name").textContent = l.ep && l.ep.name || t("unnamed");
    $("qr").showModal();
  } catch (e) { fail(e); }
}

function renderPlan() {
  const p = S.plan;
  if (!p) return;
  const sel = $("plan-preset");
  fill(sel, S.report && h("option", {value: "scan"}, t("plan_from_scan")), S.presets.map(x => h("option", {value: x.name}, LANG === "fa" ? x.label_fa : x.label_en)));
  sel.value = p.preset_name && S.presets.some(x => x.name === p.preset_name) ? p.preset_name : "scan";
  $("plan-sni").value = p.recommended_reality_sni || "cloudflare.com";
  $("plan-len").value = p.fragment_length || "10-20";
  $("plan-int").value = p.fragment_interval || "10-20";
  $("plan-doh").value = p.primary_doh || "https://9.9.9.9/dns-query";
  $("plan-frag").checked = !!p.fragment_enabled;
  $("plan-mux").checked = !!p.enable_mux;
  $("plan-noudp").checked = !!p.disable_udp_transports;
  $("plan-443").checked = !!p.force_port_443;
  $("plan-bbr").checked = p.enable_bbr !== false;
  fill($("plan-actions"), ((LANG === "fa" ? p.actions_fa : p.actions_en) || []).map(a => h("li", null, mixed(a))));
}
function collectPlan() {
  return Object.assign({}, S.plan, {
    recommended_reality_sni: $("plan-sni").value.trim() || "cloudflare.com", fragment_packets: (S.plan && S.plan.fragment_packets) || "tlshello",
    fragment_length: $("plan-len").value.trim() || "10-20", fragment_interval: $("plan-int").value.trim() || "10-20", primary_doh: $("plan-doh").value.trim(),
    fragment_enabled: $("plan-frag").checked, enable_mux: $("plan-mux").checked, mux_concurrency: (S.plan && S.plan.mux_concurrency) || 4,
    disable_udp_transports: $("plan-noudp").checked, force_port_443: $("plan-443").checked, enable_bbr: $("plan-bbr").checked,
  });
}
async function usePreset(name) {
  try {
    const r = name === "scan" ? await post("/api/report/import", {report_text: JSON.stringify(S.report)}) : await post("/api/report/import", {preset: name});
    S.plan = r.plan;
    if (r.history) S.history = r.history;
    renderPlan();
    stalePreview();
  } catch (e) { fail(e); }
}
function panelKind() {
  const k = $("panel-type").value;
  return {k, raw: k === "xray" || k === "singbox", hiddify: k === "hiddify"};
}
function renderPanelFields() {
  const {k, raw, hiddify} = panelKind();
  const show = {net: !raw, raw, marzneshin: k === "marzneshin", "3x-ui": k === "3x-ui", login: !raw && !hiddify, rebind: k !== "singbox" && !hiddify};
  $$("[data-for]").forEach(el => { el.hidden = !show[el.dataset.for]; });
  $("panel-token-label").textContent = t(hiddify ? "panel_key" : k === "3x-ui" ? "panel_cookie" : "panel_token");
  $("panel-apply").hidden = raw || hiddify;
}
function panelBody() {
  const {k} = panelKind(), tok = $("panel-token").value.trim();
  return {panel_type: k, base_url: $("panel-url").value.trim(), backend_name: $("panel-backend").value.trim(), username: $("panel-user").value.trim(), password: $("panel-pass").value, token: tok, session_cookie: k === "3x-ui" ? tok : "", two_factor_code: $("panel-2fa").value.trim(), insecure_tls: $("panel-insecure").checked, rebind_port_443: $("panel-rebind").checked, raw_config: $("panel-raw").value, plan: collectPlan()};
}
function panelLine(text, err) { $("panel-line").textContent = text; $("panel-line").classList.toggle("err", !!err); }
function stalePreview() {
  if (!S.preview) return;
  S.preview = null;
  $("panel-apply").disabled = true;
  $("srv-copy-json").hidden = true;
  if (!panelKind().raw && !panelKind().hiddify) panelLine(t("preview_stale"));
}
function serverOutput(title, text, isDiff, changes) {
  $("srv-out").hidden = false;
  $("srv-out-title").textContent = title;
  fill($("srv-changes"), (changes || []).map(c => h("li", null, c)));
  const code = $("srv-code");
  if (!isDiff) { code.textContent = text; return; }
  fill(code, String(text).split("\n").map(l => h("span", {class: /^(\+\+\+|---|@@)/.test(l) ? "hdr" : l[0] === "+" ? "add" : l[0] === "-" ? "del" : ""}, l + "\n")));
}
async function previewPanel() {
  const {hiddify} = panelKind();
  $("panel-preview").disabled = true;
  panelLine(t("working"));
  try {
    const {preview} = await post("/api/panel/preview", panelBody());
    S.preview = preview;
    const ch = preview.summary_changes || [];
    serverOutput(t("out_diff"), [preview.diff_text, preview.apply_commands].filter(Boolean).join("\n"), true, ch);
    $("srv-copy-json").hidden = !preview.after_json;
    $("panel-apply").disabled = !ch.length;
    panelLine(hiddify ? t("hiddify_hint") : ch.length ? t("preview_ready", {n: num(ch.length)}) : t("preview_none"));
  } catch (e) { S.preview = null; $("panel-apply").disabled = true; panelLine(explain(e), true); }
  $("panel-preview").disabled = false;
}
async function applyPanel() {
  const body = panelBody();
  if (!await ask(t("ask_apply"), t("ask_apply_b", {t: body.base_url}), t("apply"))) return;
  $("panel-apply").disabled = true;
  panelLine(t("working"));
  try {
    const r = await post("/api/panel/apply", body);
    S.backups = r.backups || S.backups;
    S.preview = null;
    renderBackups();
    serverOutput(t("out_result"), [r.result.message, r.result.backup_path].filter(Boolean).join("\n"), false, r.result.summary_changes);
    $("srv-copy-json").hidden = true;
    panelLine(t("applied"));
  } catch (e) { panelLine(explain(e), true); $("panel-apply").disabled = !S.preview; }
}
async function rollback(b) {
  const body = panelBody();
  if (!body.password && !body.token) return toast(t("need_login"));
  const target = body.base_url || b.target_url;
  if (!await ask(t("ask_roll"), t("ask_roll_b", {t: target + "، " + when(b.created_utc)}), t("restore"))) return;
  try {
    const r = await post("/api/panel/rollback", Object.assign(body, {backup_path: b.path, base_url: target}));
    serverOutput(t("out_result"), r.result.message || "", false);
    toast(t("restored"));
  } catch (e) { fail(e); }
}
function renderBackups() {
  fill($("backups"), !S.backups.length ? h("p", {class: "empty"}, t("no_backups")) : h("table", {class: "tbl"}, h("thead", null, h("tr", null, h("th", null, t("b_when")), h("th", null, t("b_panel")), h("th", null, t("b_target")), h("th"))),
    h("tbody", null, S.backups.map(b => h("tr", null, h("td", {class: "n"}, when(b.created_utc)), h("td", null, ltr(b.panel_type)), h("td", null, ltr(b.target_url)), h("td", {class: "end"}, h("button", {type: "button", class: "btn", onclick: () => rollback(b)}, t("restore"))))))));
}
const vpsOptions = () => ({apply_sysctl: $("vps-sysctl").checked, apply_panels: $("vps-panels").checked, restart_panels: $("vps-restart").checked, pin_fastly_host: $("vps-fastly").checked, rebind_port_443: $("plan-443").checked});
function vpsLine(text, err) { $("vps-line").textContent = text; $("vps-line").classList.toggle("err", !!err); }
async function vpsScript() { return (await post("/api/vps/script", {plan: collectPlan(), options: vpsOptions()})).script; }
async function runSSH(dry) {
  const ssh = {host: $("ssh-host").value.trim(), user: $("ssh-user").value.trim(), port: Number($("ssh-port").value) || 22, key_path: $("ssh-key").value.trim(), dry_run: dry};
  if (!ssh.host) return vpsLine(t("ssh_need"), true);
  if (!dry && !await ask(t("ask_ssh"), t("ask_ssh_b", {t: ("" + ssh.user + "@" + ssh.host + ":" + ssh.port)}), t("vps_run"))) return;
  const buttons = [$("vps-dry"), $("vps-run")];
  buttons.forEach(b => { b.disabled = true; });
  vpsLine(t("working"));
  try {
    const r = await post("/api/vps/ssh-run", {plan: collectPlan(), options: vpsOptions(), ssh});
    serverOutput(t("out_ssh"), r.output || "", false);
    vpsLine(t(dry ? "dry_done" : "applied"));
  } catch (e) {
    if (e.data && e.data.output) serverOutput(t("out_ssh"), e.data.output, false);
    vpsLine(explain(e), true);
  }
  $("srv-copy-json").hidden = true;
  buttons.forEach(b => { b.disabled = false; });
}
function setMode(m) {
  S.mode = m;
  $("mode-api").hidden = m !== "api";
  $("mode-ssh").hidden = m !== "ssh";
  $$("[data-mode]").forEach(b => b.setAttribute("aria-pressed", String(b.dataset.mode === m)));
}

const opKey = x => (x.operator || "").trim();
function niceMax(v) {
  const p = Math.pow(10, Math.floor(Math.log10(Math.max(v, 1))));
  return [1, 2, 5, 10].map(m => m * p).find(m => m >= v) || 10 * p;
}
function lineChart(box, items, series, max, joined, fmt) {
  if (items.length < 2) return fill(box, h("p", {class: "empty", dir: LANG === "fa" ? "rtl" : "ltr"}, t("chart_few")));
  const W = Math.max(260, box.clientWidth), H = 210, L = 38, R = 14, T = 12, B = 26;
  const time = i => new Date(items[i].created_utc).getTime();
  const t0 = time(0), t1 = time(items.length - 1);
  const x = i => L + (t1 > t0 ? (time(i) - t0) / (t1 - t0) : .5) * (W - L - R);
  const y = v => T + (1 - v / max) * (H - T - B);
  const svg = s("svg", {viewBox: ("0 0 " + W + " " + H), role: "img", "aria-label": box.previousElementSibling.textContent});
  for (const f of [0, .5, 1]) svg.append(s("line", {class: "g", x1: L, x2: W - R, y1: y(max * f), y2: y(max * f)}), s("text", {x: L - 8, y: y(max * f) + 4, "text-anchor": "end"}, num(max * f, 1)));
  svg.append(s("text", {x: L, y: H - 6}, rtlText(when(items[0].created_utc, true))), s("text", {x: W - R, y: H - 6, "text-anchor": "end"}, rtlText(when(items[items.length - 1].created_utc, true))));
  for (const sr of series) {
    const pts = items.map((it, i) => [i, sr.get(it)]).filter(p => p[1] != null);
    if (joined && pts.length > 1) svg.append(s("path", {class: "ln", stroke: sr.color, d: "M" + pts.map(p => x(p[0]).toFixed(1) + " " + y(p[1]).toFixed(1)).join("L")}));
    if (!joined || pts.length <= 40) pts.forEach(p => svg.append(s("circle", {class: "dot", cx: x(p[0]), cy: y(p[1]), r: 4.5, fill: sr.color})));
  }
  const cross = s("line", {class: "cross", y1: T, y2: H - B, visibility: "hidden"});
  svg.append(cross);
  svg.addEventListener("pointermove", ev => {
    const r = svg.getBoundingClientRect(), px = (ev.clientX - r.left) * W / r.width;
    let best = 0;
    items.forEach((_, i) => { if (Math.abs(x(i) - px) < Math.abs(x(best) - px)) best = i; });
    cross.setAttribute("x1", x(best));
    cross.setAttribute("x2", x(best));
    cross.setAttribute("visibility", "visible");
    const it = items[best];
    tip(ev, series.map(sr => { const v = sr.get(it); const key = h("i"); key.style.background = sr.color; return h("div", null, series.length > 1 && key, h("strong", null, v == null ? t("no_speed") : v === 0 && series.length > 1 ? t("failed_short") : fmt(v)), " ", series.length > 1 && sr.name); }), when(it.created_utc), it.operator && h("div", null, h("bdi", null, it.operator)));
  });
  svg.addEventListener("pointerleave", () => { cross.setAttribute("visibility", "hidden"); tip(null); });
  fill(box, svg, series.length > 1 && h("div", {class: "legend", dir: LANG === "fa" ? "rtl" : "ltr"}, series.map(sr => { const key = h("i"); key.style.background = sr.color; return h("span", null, key, sr.name); })), !joined && h("p", {class: "note", dir: LANG === "fa" ? "rtl" : "ltr"}, t("chart_mixed")));
}
function renderHistory() {
  const ops = [...new Set(S.history.map(opKey))];
  if (S.op === null || (S.op !== "*" && !ops.includes(S.op))) S.op = ops.length ? opKey(S.history[0]) : "*";
  const sel = $("hist-operator");
  fill(sel, h("option", {value: "*"}, t("all_ops")), ops.map(o => h("option", {value: "=" + o}, o || t("no_op"))));
  sel.value = S.op === "*" ? "*" : "=" + S.op;
  const list = S.history.filter(x => S.op === "*" || opKey(x) === S.op);
  S.picked = S.picked.filter(p => S.history.some(x => x.path === p));
  if (!$("view-history").hidden) {
    const items = list.slice().reverse(), joined = S.op !== "*" || ops.length < 2;
    lineChart($("chart-score"), items, [{name: t("h_score"), color: "var(--ink)", get: x => x.score}], 100, joined, v => num(v));
    const fast = items.filter(x => x.speed_tested);
    lineChart($("chart-speed"), fast, [{name: t("sp_dom"), color: "var(--dom)", get: x => x.dom_mbps}, {name: t("sp_intl"), color: "var(--intl)", get: x => x.intl_mbps}], niceMax(Math.max(1, ...fast.flatMap(x => [x.dom_mbps, x.intl_mbps]))), joined, mbps);
  }
  $("cmp-go").disabled = S.picked.length !== 2;
  $("cmp-hint").textContent = S.picked.length ? t("cmp_pick", {n: num(S.picked.length)}) : "";
  if (!list.length) return fill($("hist-list"), h("p", {class: "empty"}, t("hist_empty")));
  const cur = S.report && S.report.report_id;
  const rate = (x, v) => !x.speed_tested ? t("no_speed") : v > 0 ? mbps(v) : t("failed_short");
  fill($("hist-list"), h("table", {class: "tbl"}, h("thead", null, h("tr", null, h("th", null, h("span", {class: "sr"}, t("cmp_go"))), ["h_when", "hist_operator", "h_result", "h_score", "h_pass", "h_dom", "h_intl"].map(k => h("th", null, t(k))), h("th"))),
    h("tbody", null, list.map(x => {
      const label = when(x.created_utc);
      const box = h("input", {type: "checkbox", "aria-label": label});
      box.checked = S.picked.includes(x.path);
      box.addEventListener("change", () => { S.picked = box.checked ? S.picked.concat(x.path).slice(-2) : S.picked.filter(p => p !== x.path); renderHistory(); });
      return h("tr", {class: x.id === cur ? "current" : ""}, h("td", null, h("label", {class: "check"}, box)), h("td", {class: "n"}, label), h("td", {class: "clip"}, h("bdi", null, x.operator || "")), h("td", null, verdictState(x.verdict)), h("td", null, num(x.score)),
        h("td", {class: "n"}, x.probes ? t("passed_of", {a: num(x.passed), b: num(x.probes)}) : ""), h("td", {class: "n"}, rate(x, x.dom_mbps)), h("td", {class: "n"}, rate(x, x.intl_mbps)),
        h("td", {class: "end"}, h("button", {type: "button", class: "btn", onclick: () => openReport(x.path)}, t("open")), " ", h("button", {type: "button", class: "btn quiet", onclick: () => removeReport(x)}, t("del"))));
    }))));
}
async function openReport(path) {
  try {
    const r = await post("/api/report/load", {path});
    Object.assign(S, {report: r.report, plan: r.plan});
    scanLine("");
    go("status");
    renderStatus(true);
    renderPlan();
    renderHistory();
  } catch (e) { fail(e); }
}
async function removeReport(x) {
  if (!await ask(t("ask_del"), t("ask_del_b", {t: when(x.created_utc) + (x.operator ? "، " + x.operator : "")}), t("del"))) return;
  try { S.history = (await post("/api/report/delete", {path: x.path})).history || []; renderHistory(); toast(t("deleted")); } catch (e) { fail(e); }
}
async function importReports(files) {
  let n = 0;
  for (const f of files) {
    try {
      const r = await post("/api/report/import", {report_text: await f.text()});
      Object.assign(S, {report: r.report, plan: r.plan, history: r.history || S.history, op: null});
      n++;
    } catch (e) { toast(f.name + ": " + explain(e)); }
  }
  if (!n) return;
  if (n > 1) S.op = "*";
  renderStatus();
  renderPlan();
  renderHistory();
  toast(t("hist_added", {n: num(n)}));
}
async function compare() {
  const [a, b] = S.picked.map(p => S.history.find(x => x.path === p)).sort((p, q) => p.created_utc < q.created_utc ? -1 : 1);
  try { S.cmp = await post("/api/diff", {old_path: a.path, new_path: b.path, lang: LANG}); renderCompare(); $("cmp").scrollIntoView({block: "start"}); } catch (e) { fail(e); }
}
function renderCompare() {
  const c = S.cmp;
  $("cmp").hidden = !c;
  if (!c) return;
  const {old: a, new: b, diff: d} = c;
  $("cmp-title").textContent = t("cmp_title");
  const row = (label, x, y, digits, has) => {
    const dv = y - x, ok = has !== false;
    return h("tr", null, h("td", null, label), h("td", null, ok ? num(x, digits) : t("no_speed")), h("td", null, ok ? num(y, digits) : t("no_speed")), h("td", null, ok && h("bdi", {dir: "ltr", style: "font-family:inherit", class: dv > 0 ? "delta-up" : dv < 0 ? "delta-down" : ""}, dv ? signed(dv, digits) : "0" && num(0))));
  };
  const both = a.speed_tested && b.speed_tested;
  fill($("cmp-table"), h("thead", null, h("tr", null, h("th"), [["cmp_before", a], ["cmp_after", b]].map(([k, x]) => h("th", null, t(k), " (", when(x.created_utc), x.operator && [LANG === "fa" ? "، " : ", ", h("bdi", null, x.operator)], ")")), h("th", null, t("cmp_delta")))),
    h("tbody", null, h("tr", null, h("td", null, t("h_result")), h("td", null, verdictState(a.verdict)), h("td", null, verdictState(b.verdict)), h("td")), row(t("h_score"), a.score, b.score), Object.keys(a.layers).map(k => row(t("l_" + k), a.layers[k], b.layers[k])), h("tr", null, h("td", null, t("h_pass")), [a, b].map(x => h("td", null, x.probes ? t("passed_of", {a: num(x.passed), b: num(x.probes)}) : t("not_measured"))), h("td")), row(t("sp_dom") + (LANG === "fa" ? "، مگابیت" : ", Mbps"), a.dom_mbps, b.dom_mbps, 1, both), row(t("sp_intl") + (LANG === "fa" ? "، مگابیت" : ", Mbps"), a.intl_mbps, b.intl_mbps, 1, both)));
  const lists = [["cmp_added", d.added_fingerprints, sign], ["cmp_cleared", d.cleared_fingerprints, cleared], ["cmp_gained", d.gained_evasions, k => h("li", null, mark("ok"), evasionName(k))], ["cmp_lost", d.lost_evasions, k => h("li", null, mark("bad"), evasionName(k))]].filter(x => x[1] && x[1].length);
  fill($("cmp-lists"), a.probes !== b.probes && h("p", {class: "note span"}, t("cmp_uneven", {a: num(a.probes), b: num(b.probes)})), lists.length ? lists.map(([k, items, f]) => h("section", null, h("h2", null, t(k)), h("ul", {class: "signs"}, items.map(f)))) : h("p", {class: "note"}, t("cmp_same")));
}

function renderMonitor() {
  const m = S.monitor;
  const sel = $("mon-every");
  fill(sel, [15, 30, 60, 180].map(v => h("option", {value: v}, v < 60 ? t("minutes", {n: num(v)}) : t("hours", {n: num(v / 60)}))));
  sel.value = String(m.active ? m.interval_min : S.settings.monitor_interval_min || 30);
  sel.disabled = m.active;
  $("mon-toggle").textContent = t(m.active ? "mon_stop" : "mon_start");
  $("mon-flag").hidden = !m.active;
  const clock = iso => dateFmt({hour: "2-digit", minute: "2-digit"}).format(new Date(iso));
  $("mon-line").textContent = !m.active ? t("mon_off") : m.running ? t("mon_running") : m.last_error ? t("mon_error", {t: m.last_error}) : m.next_utc ? t("mon_next", {n: num(m.runs), t: clock(m.next_utc)}) : t("mon_running");
  fill($("mon-events"), (m.events || []).slice(0, 8).map(e => h("li", null, h("time", null, when(e.at_utc)), h("div", null, h("b", null, eventText(e)), h("ul", {class: "signs"}, (e.added || []).map(sign), (e.cleared || []).map(c => h("li", null, mark("ok"), t("cmp_cleared") + ": " + (SIGNS[c] ? pick(SIGNS[c]) : c))))))));
}
const eventText = e => e.old_verdict !== e.new_verdict && VERDICTS[e.new_verdict] ? pick(VERDICTS[e.new_verdict]) + (LANG === "fa" ? "، " : ", ") + t("score_from_to", {a: num(e.old_score), b: num(e.new_score)}) : t("score_from_to", {a: num(e.old_score), b: num(e.new_score)});
let monTimer = null;
async function pollMonitor() {
  clearTimeout(monTimer);
  try {
    const r = await post("/api/monitor");
    const newest = (r.monitor.events || [])[0];
    const fresh = newest && newest.at_utc !== S.seenEvent;
    const runs = S.monitor.runs;
    S.monitor = r.monitor;
    if (fresh) {
      S.seenEvent = newest.at_utc;
      toast(t("mon_change") + ": " + eventText(newest));
      if ("Notification" in window && Notification.permission === "granted") new Notification(t("mon_change"), {body: eventText(newest)});
    }
    if (r.monitor.runs !== runs) { S.history = r.history || S.history; renderHistory(); }
    renderMonitor();
  } catch (_) {}
  if (S.monitor.active) monTimer = setTimeout(pollMonitor, 15000);
}
async function toggleMonitor() {
  const active = !S.monitor.active, interval = Number($("mon-every").value);
  if (active && "Notification" in window && Notification.permission === "default") Notification.requestPermission();
  try {
    if (active) await saveSettings({monitor_interval_min: interval});
    S.monitor = (await post("/api/monitor", {active, interval_min: interval, scan: Object.assign(scanSettings(), {quick: true, nospeed: true})})).monitor;
    renderMonitor();
    clearTimeout(monTimer);
    if (active) monTimer = setTimeout(pollMonitor, 4000);
  } catch (e) { fail(e); }
}

async function saveSettings(patch) {
  Object.assign(S.settings, patch);
  await post("/api/settings", S.settings).catch(fail);
}
function setTheme(theme) {
  document.documentElement.dataset.theme = theme;
  $$("[data-theme-set]").forEach(b => b.setAttribute("aria-pressed", String(b.dataset.themeSet === theme)));
}
function setLang(l) {
  LANG = l;
  document.documentElement.lang = l;
  document.documentElement.dir = l === "fa" ? "rtl" : "ltr";
  $$("[data-i18n]").forEach(el => { el.textContent = t(el.dataset.i18n); });
  $$("[data-i18n-label]").forEach(el => el.setAttribute("aria-label", t(el.dataset.i18nLabel)));
  $$("[data-lang]").forEach(b => b.setAttribute("aria-pressed", String(b.dataset.lang === l)));
  const reg = $("scan-region"), region = reg.value || S.settings.scan.region || "ir";
  fill(reg, Object.keys(REGIONS).map(r => h("option", {value: r}, pick(REGIONS[r]))));
  reg.value = region;
  const ifc = $("scan-iface"), cur = ifc.value;
  fill(ifc, h("option", {value: ""}, t("iface_default")), S.ifaces.map(i => h("option", {value: i.name}, ("" + i.name + " (" + i.ipv4 + ")"))));
  ifc.value = cur;
  if (ifc.selectedIndex < 0) ifc.value = "";
  $("srv-out").hidden = true;
  [$("cfg-line"), $("panel-line"), $("vps-line"), $("scan-line")].forEach(el => { el.textContent = ""; });
  renderPanelFields();
  renderStatus();
  renderPlan();
  renderSites();
  renderLinks();
  renderOutput();
  renderBackups();
  renderHistory();
  renderCompare();
  renderMonitor();
}
function go(name) {
  if (!VIEWS.includes(name)) name = "status";
  VIEWS.forEach(v => { $("view-" + v).hidden = v !== name; });
  $$("#nav button").forEach(b => b.dataset.view === name ? b.setAttribute("aria-current", "page") : b.removeAttribute("aria-current"));
  if (location.hash !== "#" + name) history.replaceState(null, "", "#" + name);
  tip(null);
  scrollTo(0, 0);
  if (name === "status") renderCable();
  if (name === "history") renderHistory();
}

function wire() {
  const on = (id, ev, fn) => $(id).addEventListener(ev, fn);
  $$("#nav button").forEach(b => b.addEventListener("click", () => go(b.dataset.view)));
  $$("[data-go]").forEach(b => b.addEventListener("click", () => go(b.dataset.go)));
  $$("[data-lang]").forEach(b => b.addEventListener("click", () => { setLang(b.dataset.lang); saveSettings({lang: LANG}); }));
  $$("[data-theme-set]").forEach(b => b.addEventListener("click", () => { setTheme(b.dataset.themeSet); saveSettings({theme: b.dataset.themeSet}); }));
  on("shortcut", "click", () => post("/api/desktop/shortcut", {}).then(r => toast(t("shortcut_done", {t: r.path}))).catch(fail));
  on("scan-form", "submit", ev => { ev.preventDefault(); startScan(); });
  on("scan-stop", "click", stopScan);
  on("scan-opts-btn", "click", () => { const o = $("scan-opts"); o.hidden = !o.hidden; $("scan-opts-btn").setAttribute("aria-expanded", String(!o.hidden)); });
  on("rep-open", "click", () => open("/api/report/html?token=" + encodeURIComponent(TOKEN), "_blank", "noopener"));
  on("rep-dl", "click", () => { location.href = "/api/report/html?download=1&token=" + encodeURIComponent(TOKEN); });
  on("rep-copy", "click", () => {
    const x = S.report.summary, v = VERDICTS[x.root_cause_verdict];
    copy([("FilterNet: " + (v ? pick(v) : x.root_cause_verdict) + " (" + x.health_score + "/100)"), S.report.operator_label, ("SNI: " + (x.recommended_reality_sni || "cloudflare.com")), ("Fragment: " + (x.recommended_fragment || "none")), ("DNS: " + (x.recommended_dns || ""))].filter(Boolean).join("\n"));
  });
  on("site-form", "submit", ev => { ev.preventDefault(); checkSites($("site-input").value.split(/[\s,،]+/)); });
  fill($("site-picks"), PICKS.map(d => h("button", {type: "button", class: "btn", dir: "ltr", onclick: () => { $("site-input").value = d; checkSites([d]); }}, d)));
  on("cfg-opt", "click", tune);
  on("cfg-test", "click", () => testLinks());
  on("cfg-retest", "click", () => testLinks(S.links.map(l => l.link)));
  on("cfg-copy-ok", "click", () => copy(S.links.filter(usable).map(l => l.link).join("\n")));
  on("cfg-copy", "click", () => copy($("cfg-code").textContent));
  on("plan-preset", "change", ev => usePreset(ev.target.value));
  $$("[data-mode]").forEach(b => b.addEventListener("click", () => setMode(b.dataset.mode)));
  on("panel-type", "change", renderPanelFields);
  on("view-server", "input", stalePreview);
  on("view-server", "change", stalePreview);
  on("panel-preview", "click", previewPanel);
  on("panel-apply", "click", applyPanel);
  on("srv-copy", "click", () => copy($("srv-code").textContent));
  on("srv-copy-json", "click", () => S.preview && copy(S.preview.after_json));
  on("vps-gen", "click", () => vpsScript().then(x => { serverOutput(t("out_script"), x, false); $("srv-copy-json").hidden = true; }).catch(e => vpsLine(explain(e), true)));
  on("vps-dl", "click", () => vpsScript().then(x => download("filternet-vps-tune.sh", x)).catch(e => vpsLine(explain(e), true)));
  on("vps-dry", "click", () => runSSH(true));
  on("vps-run", "click", () => runSSH(false));
  on("hist-operator", "change", ev => { S.op = ev.target.value === "*" ? "*" : ev.target.value.slice(1); renderHistory(); });
  on("hist-import", "change", ev => { importReports([...ev.target.files]).finally(() => { ev.target.value = ""; }); });
  on("hist-import-label", "keydown", ev => { if (ev.key === "Enter" || ev.key === " ") { ev.preventDefault(); $("hist-import").click(); } });
  on("cmp-go", "click", compare);
  on("cmp-close", "click", () => { S.cmp = null; S.picked = []; renderCompare(); renderHistory(); });
  on("mon-form", "submit", ev => { ev.preventDefault(); toggleMonitor(); });
  let resize;
  addEventListener("resize", () => { clearTimeout(resize); resize = setTimeout(() => { renderCable(); renderHistory(); }, 80); });
  addEventListener("hashchange", () => go(location.hash.slice(1)));
}

async function init() {
  wire();
  setTheme(document.documentElement.dataset.theme);
  setMode("api");
  go(location.hash.slice(1));
  setLang(LANG);
  try {
    const st = await post("/api/state");
    Object.assign(S, {report: st.report || null, plan: st.plan || null, history: st.history || [], backups: st.backups || [], presets: st.presets || [], settings: st.settings, monitor: st.monitor, ifaces: st.interfaces || []});
    S.seenEvent = ((st.monitor.events || [])[0] || {}).at_utc || null;
    const c = st.settings.scan;
    $("scan-region").value = c.region || "ir";
    $("scan-operator").value = c.operator || "";
    $("scan-quick").checked = !!c.quick;
    $("scan-nospeed").checked = !!c.nospeed;
    $("scan-redact").checked = !c.show_ip;
    setLang(LANG);
    $("scan-iface").value = c.iface || "";
    if ($("scan-iface").selectedIndex < 0) $("scan-iface").value = "";
    if (st.monitor.active) pollMonitor();
  } catch (e) { scanLine(explain(e), true); }
  document.fonts.ready.then(() => { renderCable(); });
}
init();
})();
`
