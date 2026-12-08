# XRay One

A light, minimal panel that sits **beside** a headless Xray core. It never replaces the binary or `xray.service`, and `config.json` stays the only source of truth, so Xray (and tools like Muse99) keep working exactly as before. Remove the panel and nothing about Xray changes.

پنل سبک و مینیمال که **کنار** هسته‌ی XRay می‌نشیند، نه روی آن. باینری و سرویس `xray` دست نمی‌خورند و `config.json` تنها منبع حقیقت می‌ماند؛ پس کار Headless و Muse99 مثل قبل ادامه دارد. اگر پنل را پاک کنید، XRay هیچ تغییری نمی‌کند.

## What it does / امکانات

- Detects Xray on connect: binary, version, systemd status and the real config path (from the running xray process, or the unit's `ExecStart`). Inbounds made by hand or by Muse99 show up as-is.
- Installs Xray if missing, and updates it to the latest or a chosen version, with the official [XTLS/Xray-install](https://github.com/XTLS/Xray-install) script. Updating swaps only the binary; the config is untouched.
- Inbounds: list all (including ones made by hand or by Muse99), create VLESS / VMess / Trojan / Shadowsocks 2022 over TCP, WS, gRPC, XHTTP, HTTPUpgrade with REALITY, TLS or none, and delete.
- Clients: add / remove, expiry (days), traffic limit (GB), reset, re-enable; share link, QR code and a subscription URL per client (`/sub/<token>` with `Subscription-Userinfo`).
- Traffic stats: one optional click adds the stats API on `127.0.0.1` (only what is missing).
- Safety: every write is backed up, validated with `xray run -test`, and rolled back if Xray rejects it. Key order and unknown fields are preserved, so hand edits survive. Backups can be restored from the UI.
- Panel login (bcrypt, lockout), secret base path, SSL from the SSH menu. New inbounds get a free port suggested and checked; TLS inbounds can pick a certificate already on the server. Persian and English UI, light and dark.

## v0.29.0

- New tunnel method: Hysteria 2 (UDP). Xray's own Hysteria 2 (no extra program) over QUIC straight to this server's IP, with the Salamander mask on every packet, BBR inside Xray, TLS checked against this server's domain and a password per middle server. Each user connection is its own QUIC stream and UDP rides as QUIC datagrams, so users' UDP configs (mKCP, WireGuard, Hysteria) no longer stall behind lost packets the way they do inside a TCP tunnel. It needs Xray 26.3.27 or newer on both servers, is pre-armed like the other methods and joins the rotation; its port can be changed on its card.
- Tunnel cards show the method that really runs: when the method you picked does not connect and the middle server moves to a fallback, the fallback card turns green ("Active") and your card is marked "Picked, not connecting" with the last error that made it move. The server's header shows both.
- GRE now carries VLESS Encryption (the same keys as mKCP and direct). GRE encrypts nothing, so before this an observer of the link could read the tunnel's VLESS header (its UUID and destinations). GRE now needs Xray 26.6.1 or newer on the middle server. The Backhaul card says it has no encryption of its own.
- Dead UDP guard: every 2 minutes this server samples lo for 5 seconds (kernel filter, UDP only) and counts each tunneled UDP flow both ways. A flow that only receives for three samples in a row (about 5 minutes) is dead, for example a user whose phone went to sleep while the inbound keeps retransmitting, and its socket is closed with `ss -K`, which ends the tunnel connection that carried it. Nothing else is touched. An mKCP inbound may keep retransmitting to the closed port on lo until Xray restarts; that costs a little CPU but no tunnel traffic, and the guard does not count or close it again. The Tunnels tab shows what it watches and what it closed.
- Settings: a "TCP congestion control (BBR)" card shows what TCP uses now (and the queue), with a button to turn on BBR with fq (now and after reboots). Middle servers report theirs and it shows on their card (from this version of the agent). BBR is for TCP: it helps every TCP tunnel method and users' TCP configs, not UDP.

## v0.28.6

- Overview: new "Server resources" card with live CPU and RAM. Two rings show the current CPU load and RAM in use (with used / total), and a chart under the same 0-100% scale shows the last three minutes, with a hover readout. It rides the live stream the traffic chart already uses (every 2 s, read from `/proc/stat` and `/proc/meminfo`), so there is no extra request; a ring turns red at 90% or more.

## v0.28.5

- Signed activation for the unblocker DNS: besides the classic `/xo-act/<key>` link, entries accept `/xo-act2/<id>/<time>/<signature>`, an HMAC of the time under the key that is good for five minutes and only once. The key itself never crosses the network, so someone watching plain HTTP can no longer reuse it. Subscriptions announce it with `XO-Act: 2`. The classic link still works, for older apps and for browsers; other apps and ordinary configs are not affected.

## v0.28.4

- An inbound with a relay address (for example a middle server forwarding by hand) no longer shows its direct link either: the panel, QR and subscription give only the relay links. The direct port itself stays open, since the relay reaches it from outside.

## v0.28.3

- A tunneled inbound is tunnel-only: it listens on 127.0.0.1 on the main server, so the direct link to the main server's IP no longer works and is no longer shown (panel, QR, subscription). Manual relay addresses for that inbound are left out too, since they reach the main server's port directly. When the inbound's tunnel is removed, its old listen address comes back. For a direct inbound, add a new one on another port.

## v0.28.2

- Colours trimmed to Classic and the X1 family: X1 (gold), X1 Violet and X1 Mint (from the X1 app's WireGuard and VPN screens). Modes stay: auto, light, dark, true black. The own-accent picker is gone; a browser that had a removed colour goes back to Classic.
- Subscription page: the same four colours.

## v0.28.1

- New colour "X1" (the X1 app's look: near-black with soft gold, pill buttons, gold gradient buttons; a cream light version too). Pick it from ◐; also offered for the subscription page.
- The small chart under "Total traffic" is gone (it covered the text); the big live-speed chart stays.

## v0.28.0

- Adding, editing or removing an inbound no longer restarts Xray when nothing else in the config changes: the panel applies it live through the Xray API (api rmi / api adi). Other inbounds keep their connections. Anything else (routing, outbounds, API) still restarts as before, and a failed live change falls back to a restart.
- An add sent twice (the browser resending after a dropped connection) creates one inbound instead of a second one or a "port is busy" error; the busy error now names the inbound that holds the port.
- Add/edit inbound form in tabs: Basics, Transport, Security, Advanced (tabs with nothing to set are hidden). Port accepts Persian digits.
- System inbounds (API, tunnels, WARP check) sit in their own "System" folder.
- Explanations moved behind a "?" next to each title.

## v0.27.0

- Panel themes: the ◐ button opens a picker with 6 colours (Classic, Violet, Emerald, Gold, Ocean, Rose), Auto/Light/Dark/Black (OLED) mode, your own accent colour and high contrast. Saved in this browser only.
- Charts follow the theme: live chart with gradient fill and a hover readout, daily chart with download and upload stacked in one column, small speed line in the traffic card.
- Overview: core status dot, card icons, numbers that roll to new values, middle-server and WARP glance cards, share bars in the live tables.
- Vazirmatn font is now built in (web/fonts, OFL), no CDN.
- Settings: optional colour for the subscription page (default unchanged).

## v0.26.0
- Client validity can start at the first connection ("Count from first connection" in the client window): the days begin when the client first moves traffic.
- "Reset traffic every month": the client's traffic goes back to zero one month after it was turned on (or after the first connection) and every month after; a client paused only for running out of traffic comes back on by itself.
- Daily usage chart (last 30 days) in the client window and on the subscription page. Kept in `usage.json` for 62 days.
- Panel rescue: SSH menu option 12 or `xray-one rescue` shows the panel address and can put the panel back on the server IP with plain HTTP when the domain, certificate or Cloudflare breaks (client links change only if you say yes).
- Debug file: `xray-one debug [FILE]`, menu option 13 (option 7 on a middle server) or Settings → Debug file. Versions, service states, ports, recent logs and settings in one text file, with keys, passwords, UUIDs, tokens and the secret path removed.
- WARP: when the check fails because WARP does not answer, the panel suggests trying again in a few hours.

## v0.25.1
- WARP comes up in two steps: on first use or after Change IP, WARP starts on its own and inbounds and sites move to it only once it answers. If it does not answer, they stay as they are and the panel says so.
- Check button: shows WARP's exit IP and location (Cloudflare trace through a loopback-only probe inbound `xo-warp-probe`, hidden from inbound lists).
- Inbound ticks are disabled until WARP is on; the switch now reads "Turn WARP on".

## v0.25.0
- WARP exit (Settings): tick inbounds that go wholly through WARP (pick that inbound in your app when you want WARP), optional WARP+ key, and "Change IP" for a new account. Sites in the list (openai.com, gemini.google.com, geosite:openai, …) leave the main server through Cloudflare WARP, for services that refuse the server's address. A free WARP account is registered on the first save and kept in state.json; "New WARP account" replaces it. Xray gets a `wireguard` outbound `xo-warp` and a rule `xo-warp` placed after XRay One's tunnel rules and before your own rules.
- خروجی WARP برای سایت‌های انتخابی (تنظیمات): سایت‌های فهرست از Cloudflare WARP خارج می‌شوند. حساب رایگان WARP با اولین ذخیره ساخته می‌شود.

## v0.24.1

- Fix: the panel froze (login went back to the login page, lists never loaded) once a middle server reported unblocker traffic. The heartbeat counted that traffic while it held the panel's data lock, and counting needs the same lock. It is now counted after the lock is released.
- رفع اشکال: وقتی سرور میانی ترافیک تحریم‌شکن را گزارش می‌داد، پنل قفل می‌شد (بعد از ورود به صفحهٔ ورود برمی‌گشت). حالا شمارش بعد از آزاد شدن قفل انجام می‌شود.

## v0.24.0

- Moving to a new main server without changing anyone's link. Settings → Backups → "Moving to a new main server": one backup file with inbounds, users (subscription tokens, quotas, dates, folders), which inbounds go through the middle server and on which port, and the unblocker settings. Panel login, domain, SSL and the middle server list stay with each server.
- Every middle server keeps a fresh copy by itself (about hourly, at `/etc/xray-one-mid-backup.json`). Switch it to the new panel (SSH menu option 1, paste the new install command): if the new panel has no users, the middle server hands the copy over and the panel shows a bar asking to restore it. Restoring keeps every inbound's port on the middle server, so links and subscription addresses stay the same; TLS inbounds take the new panel's certificate.
- Without a middle server: Download backup / Restore from file in the panel, or `xray-one backup [FILE]` and `xray-one restore FILE` (SSH menu option 11). Works even when the old panel's web page is filtered.
- A step-by-step guide sits under the backup card in the panel.

## v0.23.1

- Switching a middle server to another main server (menu option 1) now keeps its subscription mirror (domain, port, certificate), so friends' subscription links stay the same.

## v0.23.0

- Subscription mirror on a middle server: SSH menu on the middle server (`xray-one`) → option 6 asks for a domain (A record to the middle server, not proxied) and a port (default 2096), gets a Let's Encrypt certificate and serves `https://<domain>:<port>/sub/<token>`. Every answer is fetched from the panel through the tunnel, so a filtered panel domain or IP does not stop updates; the last good answer is kept for 14 days and served while the tunnel is down. Only `/sub/` is answered, with a per-address rate limit. The certificate renews by itself.
- The panel learns the mirror from the heartbeat. It becomes the main subscription address when none is set; otherwise it is listed under Settings and on the subscription page as a backup address. The client's token is the same everywhere.
- Settings: more subscription addresses (one per line), and a subscription-only listener port for a Cloudflare proxied subdomain (panel certificate, SSL mode Full, optional "Cloudflare addresses only"). Configs inside the subscription keep the server domain, never the Cloudflare name.
- Plain answers carry `XO-Subs` (every address of that subscription) for the X1 app.
- آینه‌ی اشتراک: روی سرور واسط، منوی SSH گزینه‌ی 6 دامنه و پورت می‌گیرد، گواهی Let's Encrypt می‌گیرد و `/sub/` را از داخل تانل از پنل می‌آورد؛ اگر دامنه یا آی‌پی پنل فیلتر شود، به‌روزرسانی از این آدرس ادامه دارد. در تنظیمات پنل هم آدرس‌های پشتیبان و پورت مخصوص Cloudflare اضافه شد.

## v0.22.0

- Presets cut to 17 (VLESS REALITY, VLESS TLS, VLESS Encryption, Hysteria2, SS-2022, SOCKS, HTTP, WireGuard). VMess, Trojan, plain VLESS and legacy Shadowsocks presets are gone; existing inbounds stay.
- Tunnel VLESS outbounds use the flat form (address/port/id) instead of `vnext`, which new Xray removes. Re-arm tunnels after updating.
- Clients can be renamed (their subscription link stays the same).

## v0.21.1

- Browser check page for the X1 app: `http://<entry-ip>/xo-check` on each unblocker entry opens a page that tests whether the browser really uses the entry's DNS (it fetches `check.xray-one`). If it does not, the page says how to turn off Secure DNS / DNS over HTTPS in Chrome and Firefox and Private DNS on the phone.
- برای اپ X1: صفحه‌ی `http://<آی‌پی ورودی>/xo-check` در مرورگر نشان می‌دهد مرورگر از DNS ورودی استفاده می‌کند یا نه، و اگر نه، راه خاموش کردن DNS امن کروم و فایرفاکس و Private DNS را می‌گوید.

## v0.21.0

- For the XO app (github.com/sahand363/xo-client): the plain subscription answer now carries `XO-Unblock` (the entry addresses) and `XO-Unblock-Hours`.
- A config added to the app by hand can activate the unblocker on its own: every client's id or password is also an activation key (`sha256("xo-sni:cred:"+secret)`), counted against that user's data.
- Test name `check.xray-one`: an entry's DNS answers it with its own address for an activated address, and `http://check.xray-one/` says `XO-OK` or `XO-NOACT`. Apps and browsers use it to check the DNS path.
- برای اپ XO: ساب آدرس ورودی‌های تحریم‌شکن را در هدر می‌فرستد، کانفیگ دستی هم با رمز خودش فعال می‌شود، و اسم تست `check.xray-one` درستی مسیر DNS را نشان می‌دهد.

## v0.19.3
- After installing or updating Xray from the menu or the panel, the Xray service that really runs is restarted (not always `xray`), and only the standard `xray` unit (or a disabled detected one) is enabled. The panel's Xray update now replaces the binary that service runs (its `ExecStart`), and the new binary is tested in a folder the service's own user (for example `nobody`) can run it from.
- The panel's own test runs (`xray run -test`) and the middle-server relays (`xray-one*` services) are never mistaken for the main Xray; a user session is never taken for its service.
- `xray-one uninstall` on a main server also removes its FRP / Backhaul client services, its GRE links with their firewall rules, and the GRE address on `lo` (kept while Xray's config still listens on it). A GRE link that is moved to a new address also loses its old firewall rules, duplicates included.
- Port checks match the protocol: WS, XHTTP, REALITY and Direct need the TCP port free, WireGuard and mKCP the UDP port. WS, XHTTP and REALITY can swap ports in one save.
- A failed config change on a server that had no config removes the file again instead of leaving an empty one. Restoring a backup puts the current tunnels back on top of it.
- Fixes: a middle server's card no longer shows a raw label for an unknown method; the middle server's install text names the menu's current options.
- بعد از نصب یا به‌روزرسانی Xray از منو یا پنل، همان سرویس Xray که واقعاً اجرا می‌شود ری‌استارت می‌شود (نه همیشه `xray`) و فقط سرویس استاندارد `xray` (یا سرویس پیداشده‌ای که غیرفعال است) فعال می‌شود. به‌روزرسانی Xray در پنل حالا همان فایل اجرایی سرویس را عوض می‌کند و فایل جدید در پوشه‌ای تست می‌شود که کاربر خود سرویس (مثلاً `nobody`) بتواند اجرایش کند.
- اجرای آزمایشی پنل (`xray run -test`) و رله‌های سرور میانی (سرویس‌های `xray-one*`) دیگر با Xray اصلی اشتباه گرفته نمی‌شوند.
- دستور `xray-one uninstall` روی سرور اصلی سرویس‌های FRP / Backhaul، لینک‌های GRE و قوانین فایروالشان و آدرس GRE روی `lo` را هم پاک می‌کند (اگر کانفیگ Xray هنوز روی آن آدرس گوش می‌دهد، آدرس می‌ماند).
- بررسی پورت با پروتکل جور است: WS و XHTTP و REALITY و Direct پورت TCP آزاد می‌خواهند، WireGuard و mKCP پورت UDP. پورت‌های WS و XHTTP و REALITY را حالا می‌شود در یک ذخیره با هم جابه‌جا کرد.
- تغییر ناموفق کانفیگ روی سروری که کانفیگ نداشت، فایل را پاک می‌کند و فایل خالی به‌جا نمی‌گذارد. بازگردانی بکاپ، تانل‌های فعلی را دوباره روی آن اعمال می‌کند.

## v0.19.2
- Fix: on a main server that runs more than one Xray service (for example `xray` and a second one like `xray-samsung`), the panel edited one Xray's config but restarted the other, so the tunnel inbounds never went live and every middle server failed its first connection (FRP: "connect to local service 127.0.0.1:… connection refused"; also the "port 8888/9999 is busy" errors). The panel now edits the Xray that runs under `xray.service`, and if Xray runs only under another service, it restarts that one.
- رفع خطا: روی سرور اصلی‌ای که بیش از یک سرویس Xray دارد (مثلاً `xray` و `xray-samsung`)، پنل کانفیگ یکی را ویرایش و دیگری را ری‌استارت می‌کرد؛ برای همین ورودی‌های تانل هیچ‌وقت بالا نمی‌آمدند و هیچ سرور میانی‌ای اولین اتصال را نمی‌گرفت (و خطای «پورت 8888/9999 مشغول است» هم از همین بود). حالا پنل همان Xray زیر `xray.service` را ویرایش می‌کند و اگر Xray فقط زیر سرویس دیگری اجرا شود، همان را ری‌استارت می‌کند.

## v0.19.1
- A middle server that never connected can start over on another method from its own card: click another method's card, and the panel gives a new install command for it (for GRE, FRP, Backhaul and SSH it asks the middle server's IP when it doesn't have it). No more deleting the server and adding it again to try the next method. Running the new command on the middle server reinstalls there in place, and what the earlier method left (GRE link, FRP or Backhaul service) is removed first.
- `xray-one uninstall` on a middle server removes everything XRay One put there: every main server's services and folders, FRP and Backhaul services, GRE links and their firewall rules, its Xray, and leftovers of half-finished installs. It asks first; `xray-one uninstall -y` doesn't ask and also deletes the program. Also in the middle server's menu (option 9). The panel's removal command is now `xray-one uninstall -y`.
- سرور میانی‌ای که هنوز وصل نشده، از همان کارت روی روش دیگری از اول شروع می‌شود: روی کارت روش دیگر بزنید تا دستور نصب تازه بگیرید؛ دیگر لازم نیست سرور را پاک کنید و دوباره بسازید. اجرای دستور جدید روی سرور میانی همان‌جا دوباره نصب می‌کند و باقی‌ماندهٔ روش قبلی (لینک GRE، سرویس FRP یا Backhaul) را پاک می‌کند.
- دستور `xray-one uninstall` روی سرور میانی همه‌چیز XRay One را پاک می‌کند (سرویس‌ها، پوشه‌ها، لینک‌های GRE، Xray و باقی‌مانده‌های نصب نیمه‌کاره). با `-y` بدون پرسیدن و همراه خود برنامه پاک می‌کند. در منوی سرور میانی هم هست (گزینهٔ ۹).

## v0.19.0
- Back to one main server per middle server (the 0.17.0 "several main servers" feature is withdrawn: it made busy ports and GRE confusing). A middle server's install now reinstalls the same main server in place, or asks to replace it with the new one (`--replace`); `--add` is refused. The menu's "Add a main server" is now "Switch to another main server".
- Middle servers that already serve several main servers keep working, and the menu shows a warning: keep one and remove the others (option 2). With one main server left, no port range is suggested and GRE is never "busy".
- Also includes v0.18.1 (a busy tunnel method port moves to a free one by itself).
- هر سرور میانی دوباره فقط به یک سرور اصلی (خارج) وصل می‌شود. نصب روی سرور میانی‌ای که به سرور اصلی دیگری وصل است، می‌پرسد که آن را جایگزین کند یا نه؛ گزینهٔ «افزودن» حذف شد. سرورهای میانی‌ای که الان به چند سرور اصلی وصل‌اند کار می‌کنند، ولی منو هشدار می‌دهد که یکی را نگه دارید و بقیه را حذف کنید (گزینهٔ ۲).

## v0.18.1
- A tunnel method's port that another program (or an inbound) took no longer blocks every tunnel change. When no middle server is on that method right now, the panel moves it to a free port by itself (XHTTP, REALITY, WireGuard, mKCP and Direct). Only a method a middle server uses at that moment stops with an error, and the error now names the program holding the port.
- پورت اشغال‌شدهٔ یک روش تانل دیگر جلوی همهٔ تغییرات تانل (عوض کردن روش یا پورت‌ها) را نمی‌گیرد. اگر هیچ سرور میانی همین الان روی آن روش نباشد، پنل خودش آن را به یک پورت آزاد می‌برد؛ فقط روشی که در حال استفاده است خطا می‌دهد و خطا نام برنامه‌ای که پورت را گرفته می‌گوید.

## v0.3
- One subscription link with every config on the server (shown at the top of the panel; "New link" rotates it). Per-client subscriptions still work.
- Quick setup: tick any of 20 ready-made types (REALITY, TLS, plain); each gets a free port and one shared client.
- Relays: add a relay / CDN IP (and optional port) to one inbound or to all selected ones; links and subscriptions get an extra copy per relay, while SNI / REALITY stay those of the real server.

## v0.8
- One tunnel system: WireGuard and mKCP are now methods of the rotating tunnel, next to WS, XHTTP and REALITY. A middle server uses one method and searches the others when it can't reach the main server; dedicated (pinned) tunnels are gone and old pins go back to rotation automatically.
- "In rotation" tick on every method card: untick a method to keep a middle server from rotating to it (the active method always stays in).
- mKCP is VLESS over mKCP with VLESS Encryption and the mkcp-legacy mask; WireGuard carries VLESS inside it. Both need the main server's UDP address (Tunnels tab), and mKCP needs Xray 26.6.1+ on both servers.

یک سیستم تانل: WireGuard و mKCP حالا روش‌های تانل چرخشی‌اند، کنار WS و XHTTP و REALITY. تیک «در چرخش» روی هر کارت روش، آن روش را از چرخش آن سرور میانی بیرون می‌برد.

- 0.8.2: Scan and Check buttons beside the tunnel's REALITY site (Check tests it from this server and from every connected middle server, since the reverse path uses it there too); "?" notes for single-user links, the middle server domain and the REALITY site; a certificate error for a middle server's old domain no longer shows after the domain changes; the panel's files are never served from an old browser cache.

۰.۸.۲: دکمه‌های اسکن و بررسی کنار سایت REALITY تانل (بررسی از این سرور و همه‌ی سرورهای میانی)، علامت «?» با توضیح کوتاه، و حذف اروِر SSL دامنه‌ی قبلی سرور میانی.

## v0.9
- Four more methods in the same rotating tunnel: **GRE** (a kernel GRE link between the two servers' IPs, VLESS inside), **FRP** (frps on the middle server, frpc here dials it; protocol tcp, kcp, quic or websocket), **Backhaul** (server there, client here; tcpmux, tcp, wsmux or ws) and **SSH** (an SSH server built into the agent; this server logs in with its key and opens a remote forward; looks like plain SSH). FRP and Backhaul can run over the GRE link. Each has its card, port (opened on the middle servers), protocol and "In rotation" tick.
- They carry VLESS like WireGuard and land on the same local inbound. FRP, Backhaul and SSH are dialed by this server (like the reverse path), so they still work when the middle server cannot reach out. The middle server gets the FRP and Backhaul programs from this server through its tunnel.
- Middle servers need agent 0.9.0 (run the install command once more). GRE needs public IPs on both servers (no NAT) and protocol 47 allowed.

چهار روش تازه در همان تانل چرخشی: GRE، FRP (با انتخاب پروتکل)، Backhaul (با انتخاب پروتکل) و SSH. FRP و Backhaul می‌توانند روی GRE هم بروند.

- 0.9.1: rotation judges a way by real traffic, not only by heartbeats: every 5 minutes (and on every new way) the middle server downloads 256 KB from this server over it; two failures in a row and it moves to the next way. "TLS fragment" switch on the WS and XHTTP cards. A middle server on the reverse path tries the direct path again every 10 minutes, and a method switch is allowed there too. Needs agent 0.9.1.

۰.۹.۱: چرخش با ترافیک واقعی قضاوت می‌کند نه فقط با پینگ (هر ۵ دقیقه یک دانلود ۲۵۶ کیلوبایتی)؛ گزینه‌ی «تکه‌تکه کردن TLS» برای WS و XHTTP؛ سرور میانی روی مسیر برگشت هر ۱۰ دقیقه مسیر مستقیم را دوباره امتحان می‌کند و عوض کردن روش آنجا هم ممکن است.

## v0.18.0
- New tunnel method "Direct": VLESS (with VLESS Encryption) over plain TCP straight to the main server's IP, nothing else around it. The lightest and lowest-delay method, close to a port forward; it joins the rotation like the others. It needs Xray 26.6.1 or newer on both servers and the main server's public address (the same as mKCP); open its TCP port on the main server's firewall.
- "Reuse connections (mux)" switch for WS and Direct: user connections share a few tunnel connections, so a new one skips the handshake with the main server (lower ping in client tests). Off by default.
- Every method can be the starting method when adding a middle server: Direct, FRP, Backhaul and SSH too. FRP, Backhaul and SSH need the middle server's address (the main server dials it); the middle server downloads FRP or Backhaul from GitHub at that first start.
- GRE on a middle server shared by two main servers: only one may use GRE there (both would use the same addresses inside it). The second sees GRE as not ready in its panel with the reason, rotation skips it, and an install that starts on GRE stops with a clear message.
- Middle servers must be updated (run the install command again) for Direct, starting on FRP/Backhaul/SSH and the GRE check.
- روش تانل تازهٔ «مستقیم»: VLESS رمزشده روی TCP ساده، مستقیم به IP سرور اصلی؛ سبک‌ترین و کم‌تأخیرترین روش، نزدیک به پورت‌فوروارد، و مثل بقیه در چرخش است. گزینهٔ «استفادهٔ دوباره از اتصال» برای WS و مستقیم پینگ تست را پایین می‌آورد. همهٔ روش‌ها در لیست شروع هستند. اگر GRE روی سرور میانی مال یک سرور اصلی باشد، سرور اصلی دوم آن را آماده‌نشده با دلیل می‌بیند. سرورهای میانی باید به‌روز شوند.

## v0.17.0
- One middle server can serve several main servers. Run the second main server's install command on the middle server and choose "Add"; the first one keeps working unchanged. Each main server gets its own services, control port and links on the middle server.
- The middle server reports every port in use (by other programs and by the other main servers' tunnels, even ones not listening right now) to each panel, which never puts a tunnel on them. When an inbound's own port is taken there, the panel picks a free one, from a suggested range per main server (20000-29999 for the first, 30000-39999 for the second); nothing is forced, and existing ports stay as they are.
- `xray-one` on a middle server opens its own menu: main servers connected, add or remove one, ports in use, restart, log.
- Also includes v0.16.3 (Persian digits in the Xray version box; Xray update card hidden until Xray is installed).
- یک سرور میانی می‌تواند به چند سرور اصلی وصل باشد. دستور نصب سرور اصلی دوم را روی سرور میانی اجرا کنید و «Add» را بزنید؛ اولی بدون تغییر کار می‌کند. سرور میانی همهٔ پورت‌های اشغال را به هر پنل خبر می‌دهد و پنل تانل را روی آن‌ها نمی‌گذارد؛ بازهٔ پورت فقط پیشنهاد است. دستور `xray-one` روی سرور میانی منوی خودش را باز می‌کند.

## v0.16.3
- The Xray version box accepts Persian and Arabic digits. The Xray update card on Overview is hidden until Xray is installed (it said "up to date" with no core).
- کادر نسخهٔ اکس‌ری اعداد فارسی را هم می‌پذیرد. کارت به‌روزرسانی اکس‌ری تا وقتی هسته نصب نشده نمایش داده نمی‌شود.

## v0.16.2
- Installing Xray (installer, menu, panel) no longer fails with "HTTP/2 stream … not closed cleanly / Failed to get release list": the panel finds the newest version itself and gives it to Xray's install script, which then skips GitHub's long release list.
- نصب اکس‌ری دیگر با خطای «Failed to get release list» شکست نمی‌خورد: پنل خودش آخرین نسخه را پیدا می‌کند و به اسکریپت نصب می‌دهد.

## v0.16.1
- Installer asks whether to install Xray when it is missing; an Xray already on the server is detected and left as is.
- SSL from the menu: when port 80 is busy it names the program holding it and offers to pause that service for about a minute, then starts it again. Renewals and middle servers pause web servers (nginx, apache, …) the same way.
- نصب‌کننده اگر اکس‌ری نصب نباشد می‌پرسد نصب شود یا نه؛ اگر از قبل نصب باشد خبر می‌دهد و دست نمی‌زند. موقع گرفتن گواهی، اگر پورت ۸۰ مشغول باشد نام برنامه را می‌گوید و پیشنهاد می‌دهد برای حدود یک دقیقه متوقفش کند و بعد دوباره روشنش کند.

## v0.16.0

- Live speed per inbound and per client on Overview (download and upload, every 2 s, busiest first, idle hidden). It runs only while Overview is open. Per-inbound counters are turned on in Xray once (one core restart).
- Settings has a switch to turn it off; when off, the panel never reads these counters.
- سرعت زندهٔ هر اینباند و هر کلاینت در صفحهٔ اول (دانلود و آپلود، هر ۲ ثانیه، پرمصرف‌ترین بالا). فقط وقتی صفحهٔ اول باز است کار می‌کند. شمارنده‌های اینباند یک بار در اکس‌ری روشن می‌شوند (یک بار ری‌استارت هسته).
- در تنظیمات کلید خاموش کردنش هست؛ وقتی خاموش است پنل این شمارنده‌ها را اصلاً نمی‌خواند.

## v0.15.4

- New app icon (X1) as the panel favicon, beside the panel name, and on the subscription page.
- آیکون تازهٔ برنامه (X1) به‌عنوان نشانک مرورگر، کنار نام پنل و در صفحهٔ اشتراک.

## v0.15.3

- The Xray update card (current version, newest version, "Check now", and the update button that appears only when a newer one exists) moved from Settings to the bottom of the Overview page.
- "Alt address" is now called "Personal tunnel address" (same feature: put your own tunnel's middle-server IP and the links use it with the same ports).
- «آدرس جایگزین» حالا «آدرس تانل شخصی» نام دارد (همان قابلیت).
- کارت به‌روزرسانی اکس‌ری (نسخه‌ی فعلی، آخرین نسخه، «بررسی الان» و دکمه‌ی به‌روزرسانی) از تنظیمات به پایین صفحه‌ی اول آمد.

## v0.15.2

- Removed the "all configs" subscription link (and its bar above the tabs); its old link now returns 404. For your own access to everything, make a client for yourself and give it the inbound folders you want.
- لینک اشتراکِ «همه‌ی کانفیگ‌ها» حذف شد؛ برای دسترسی خودتان یک کلاینت بسازید و پوشه‌های دلخواه را به آن بدهید.

## v0.15.1

- "Select all" on the inbound list now picks only what you can see: inbounds outside folders and those in open folders. Each inbound folder has its own checkbox to select everything inside it, open or closed.
- «انتخاب همه» فقط اینباندهای قابل‌دیدن (بیرون پوشه یا داخل پوشه‌ی باز) را انتخاب می‌کند؛ هر پوشه هم تیک جدا برای انتخاب همه‌ی محتوایش دارد.

## v0.15.0

- Folders for inbounds and clients: create, rename and delete them with the "New folder" button; folders start closed and open as a tree. Pick a folder when creating or editing an inbound or a client, or move selected inbounds at once.
- A client can take a whole inbound folder: it is put on every inbound in it, including inbounds added to the folder later.
- پوشه برای اینباندها و کلاینت‌ها: پوشه‌ها بسته‌اند و با زدن به‌صورت درختی باز می‌شوند. هنگام ساخت کلاینت می‌شود کل یک پوشه را انتخاب کرد و اینباندهای بعدی آن پوشه هم خودکار اضافه می‌شوند.

## v0.14.1

- Unblocker traffic now counts against the subscription that activated the address (main and middle servers); every address activated with one subscription uses that subscription's data.
- ترافیک تحریم‌شکن از حجم اشتراکی که آی‌پی را فعال کرده کم می‌شود؛ همه‌ی آی‌پی‌های یک اشتراک از همان حجم مصرف می‌کنند.

## v0.14.0
- The panel, the subscription page and the unblocker activation page now open in English and have a language picker (globe button) with 15 languages: English, فارسی, العربية, اردو, Türkçe, Türkmençe, Русский, Беларуская, 中文, 조선어, မြန်မာ, Tiếng Việt, Español, አማርኛ, ትግርኛ. The choice is saved in the browser; Persian, Arabic and Urdu are right to left. The SSH menu stays English.
- پنل، صفحه‌ی اشتراک و صفحه‌ی فعال‌سازی تحریم‌شکن حالا پیش‌فرض انگلیسی‌اند و دکمه‌ی انتخاب زبان (۱۵ زبان) دارند؛ انتخاب در مرورگر ذخیره می‌شود.
- Translations live in `i18n/<code>.json`; run `python3 i18n/build.py` after editing them (it writes `web/i18n.js` and `i18n_gen.go`).

## v0.13.1

- Unblocker names: next to "+ domain" there is "+ only this" to add just that name (for example challenges.cloudflare.com, not all of cloudflare.com).
- Method cards keep the port and options at the bottom, just above the test, so every card lines up; each "?" sits right after its words.
- New ready list "Speed test" (speed.cloudflare.com) to measure the unblocker path in a browser.
- Epic list adds hcaptcha.com, challenges.cloudflare.com, statsigapi.net and featureassets.org (its sign-in captcha failed without them).

## v0.13.0

- The game unblocker has its own tab, in four parts: domains, entry servers (main or middle, with the DNS address of each), active addresses (IP, user, entry, until when, with a Remove button) and the names active devices asked for, with a one-tap Add for names not in the list.
- Middle servers report their active addresses and names with agent 0.13.0 (run a new install command on them).
- Tunnel method cards share one layout: title, words, port, then one row per option (box, words, its own ?), then state and test.

## v0.12.0

- Game unblocker (Tunnels tab): a DNS + SNI entry on the main server or any middle server, for games and sites that refuse Iranian addresses. Only listed domains pass (DNS and proxy), only addresses a user activated from their subscription page may use it; on a middle server traffic goes through the tunnel to the main server. Needs ports 53, 80, 443 free on the entry. Not a filter bypass.
- Subscription page: apps and WireGuard now come before the config list.
- Hidden "?" notes no longer make windows scroll sideways.

## v0.11.0

- New starting methods for a middle server: besides WS, XHTTP and REALITY, the first connection can now go over WireGuard, mKCP (both UDP) or GRE, for networks where all three TCP methods are blocked. The keys travel inside the install command. GRE needs the middle server's public IPv4 address (taken from the SSH field when it is an IP, or a field shown only for GRE). FRP, Backhaul and SSH still join after the server connects. A method this server cannot offer yet is refused with a clear message.

## v0.10.0

- Subscription page: opening a user's subscription link in a browser shows usage, remaining data, days left, status, every config with copy and QR, WireGuard files with QR, "Add to app" buttons and download links (v2rayNG, Hiddify, Streisand, V2Box, WireGuard). Persian/English, dark/light. VPN apps still get the normal subscription. Add `?raw` to force the plain list.
- Traffic stats are turned on automatically, so every user's usage is counted and data limits work.
- WireGuard users' traffic is counted too (needs Xray 26.6.27 or newer).

## v0.9.3

- Fixed missing labels on the Xray core card, reverse path ports and the starting method (they showed internal key names).
- Inbounds are numbered in list order (numbers are only a visual help and shift when one is deleted).
- Cleaner SSH menu (`xray-one`): framed header, options in one numbered column grouped as Panel and System.

## v0.9.2
- Dark / light switch in the top bar. / دکمه‌ی تاریک و روشن.
- Xray core card: checks GitHub daily, shows this server and outdated middle servers; updates only on the button, after testing the config (a failed test only warns). / بررسی روزانه‌ی نسخه‌ی Xray؛ آپدیت فقط با دکمه.
- Reverse path ports on the middle server follow this server's tunnel ports and can be set per middle server. / پورت‌های مسیر برگشتی هم‌سان و قابل ویرایش.
- Select-all per group in quick inbounds; "?" notes for backups, raw config, starting method; backup times in local time.

## Install / نصب

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/sahandfarshad/xray-one/main/install.sh)
```

No questions. It picks a free random port, a secret path and a random password, prints the panel URL and login, then opens the SSH menu.

بدون سؤال نصب می‌شود: یک پورت آزاد تصادفی، مسیر مخفی و رمز تصادفی می‌سازد، آدرس پنل و رمز را نشان می‌دهد و بعد منوی SSH باز می‌شود.

## SSH menu / منوی SSH

Run `xray-one` on the server any time:

1. Change username / password
2. Change panel port (checks the port is free and suggests one)
3. Change secret path
4. SSL: get a new Let's Encrypt certificate (auto-renewed), reuse a certificate already on the server (certbot, Muse99, acme.sh; reloaded automatically after their renewals), or turn SSL off
5. Server address used in client links
6. Install / update Xray core
7. Restart panel · 8. Logs · 9. Update XRay One · 10. Uninstall XRay One

Also: `xray-one update`, `xray-one uninstall`, `xray-one detect`.

## Files

| Path | What |
|---|---|
| `/usr/local/bin/xray-one` | the panel binary |
| `/etc/xray-one/panel.json` | panel settings and login hash |
| `/etc/xray-one/state.json` | panel-only data: expiry, limits, usage, subscription tokens |
| `/etc/xray-one/backups/` | config backups (last 40) |

Xray never reads these. Uninstall: `systemctl disable --now xray-one && rm -rf /usr/local/bin/xray-one /etc/xray-one /etc/systemd/system/xray-one.service`.

## Notes

- Expiry and traffic limits are enforced by the panel (it pauses the client by moving it out of the config and restores it on re-enable). If the panel is stopped, Xray keeps serving and nobody is cut off.
- Changes apply by restarting `xray` (a second or two). Configs with comments are shown read-only.
- Build: `CGO_ENABLED=0 go build -o xray-one .` (Go 1.23+). Releases are built by GitHub Actions on `v*` tags.
