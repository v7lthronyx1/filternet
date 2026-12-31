package studio

const studioIndexHTML = `<!DOCTYPE html>
<html lang="{{.Lang}}" dir="{{.Dir}}" data-theme="{{.Theme}}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="fn-token" content="{{.Token}}">
<title>FilterNet Studio</title>
<link rel="icon" type="image/svg+xml" href="{{.FaviconURI}}">
<link rel="stylesheet" href="/app.css">
</head>
<body>
<a class="skip" href="#main" data-i18n="skip"></a>
<div class="app">
  <aside class="side">
    <div class="brand">
      <span class="brand-mark" aria-hidden="true">{{.LogoSVG}}</span>
      <span class="brand-name">FilterNet</span>
    </div>
    <nav class="nav" id="nav" data-i18n-label="nav">
      <button type="button" data-view="status"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 12h4l3-7 4 14 3-7h4"/></svg><span data-i18n="nav_status"></span></button>
      <button type="button" data-view="sites"><svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="11" cy="11" r="7"/><path d="m20 20-4-4"/></svg><span data-i18n="nav_sites"></span></button>
      <button type="button" data-view="configs"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7L12 5"/><path d="M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7L12 19"/></svg><span data-i18n="nav_configs"></span></button>
      <button type="button" data-view="server"><svg viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="4" width="18" height="6" rx="1.5"/><rect x="3" y="14" width="18" height="6" rx="1.5"/><path d="M7 7h.01M7 17h.01"/></svg><span data-i18n="nav_server"></span></button>
      <button type="button" data-view="history"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 19V5M4 19h16M8 15l4-5 3 3 5-7"/></svg><span data-i18n="nav_history"></span><i class="nav-flag" id="mon-flag" hidden></i></button>
    </nav>
    <div class="side-foot">
      <div class="seg" role="group" data-i18n-label="lang"><button type="button" data-lang="fa">فارسی</button><button type="button" data-lang="en">English</button></div>
      <div class="seg" role="group" data-i18n-label="theme"><button type="button" data-theme-set="dark" data-i18n="theme_dark"></button><button type="button" data-theme-set="light" data-i18n="theme_light"></button></div>
      <button type="button" class="btn quiet" id="shortcut" data-i18n="shortcut"></button>
      <p class="credit"><bdi dir="ltr">v{{.Version}}</bdi> <a href="{{.RepoURL}}" target="_blank" rel="noopener">{{.Author}}</a></p>
    </div>
  </aside>

  <main class="main" id="main" tabindex="-1">

    <section class="view" id="view-status">
      <header class="verdict">
        <div class="verdict-text">
          <p class="meta" id="rep-meta"></p>
          <h1 id="headline"></h1>
        </div>
        <p class="score" id="score" hidden><strong id="score-num"></strong><span id="score-of"></span></p>
      </header>

      <div class="stage">
        <div class="cable" id="cable">
          <div class="stations top" id="st-top"></div>
          <svg id="cable-svg" role="img"></svg>
          <div class="stations bottom" id="st-bottom"></div>
        </div>
        <ul class="key" id="cable-key"></ul>
      </div>

      <form class="scanbar" id="scan-form">
        <button type="submit" class="btn primary" id="scan-start" data-i18n="scan_start"></button>
        <button type="button" class="btn danger" id="scan-stop" data-i18n="scan_stop" hidden></button>
        <button type="button" class="btn" id="scan-opts-btn" aria-expanded="false" aria-controls="scan-opts" data-i18n="scan_options"></button>
        <p class="scan-line" id="scan-line" role="status"></p>
        <span class="spacer"></span>
        <button type="button" class="btn quiet" data-needs-report id="rep-open" data-i18n="rep_open"></button>
        <button type="button" class="btn quiet" data-needs-report id="rep-dl" data-i18n="rep_dl"></button>
        <button type="button" class="btn quiet" data-needs-report id="rep-copy" data-i18n="rep_copy"></button>
        <progress id="scan-bar" max="100" value="0" hidden></progress>
        <fieldset class="opts" id="scan-opts" hidden>
          <label class="field"><span data-i18n="region"></span>
            <select id="scan-region"></select></label>
          <label class="field"><span data-i18n="iface"></span><select id="scan-iface"></select><small data-i18n="iface_hint"></small></label>
          <label class="field"><span data-i18n="operator"></span><input type="text" id="scan-operator" maxlength="80" autocomplete="off"><small data-i18n="operator_hint"></small></label>
          <div class="checks">
            <label class="check"><input type="checkbox" id="scan-quick"><span data-i18n="quick"></span></label>
            <label class="check"><input type="checkbox" id="scan-nospeed"><span data-i18n="nospeed"></span></label>
            <label class="check"><input type="checkbox" id="scan-redact" checked><span data-i18n="redact"></span></label>
          </div>
        </fieldset>
      </form>

      <div id="report-body" hidden>
        <div class="cols lead">
          <section>
            <h2 data-i18n="advice"></h2>
            <dl class="advice" id="advice"></dl>
            <div class="row">
              <button type="button" class="btn" data-go="configs" data-i18n="use_on_configs"></button>
              <button type="button" class="btn" data-go="server" data-i18n="use_on_server"></button>
            </div>
          </section>
          <section>
            <h2 data-i18n="layers"></h2>
            <div class="meters" id="layers"></div>
          </section>
        </div>

        <section>
          <div class="head">
            <h2 data-i18n="tricks"></h2>
            <div class="seg" id="probe-filter" role="group" data-i18n-label="filter"></div>
          </div>
          <div class="tricks" id="tricks"></div>
        </section>

        <div class="cols">
          <section>
            <h2 data-i18n="signs"></h2>
            <ul class="signs" id="signs"></ul>
          </section>
          <section>
            <h2 data-i18n="speed"></h2>
            <div class="meters" id="speeds"></div>
            <h2 data-i18n="snis"></h2>
            <table class="tbl" id="snis"></table>
          </section>
        </div>

        <section>
          <h2 data-i18n="findings"></h2>
          <ul class="prose split" id="findings"></ul>
        </section>
      </div>
    </section>

    <section class="view" id="view-sites" hidden>
      <header class="page"><h1 data-i18n="sites_title"></h1><p data-i18n="sites_sub"></p></header>
      <form class="ask" id="site-form">
        <label class="sr" for="site-input" data-i18n="sites_label"></label>
        <input type="text" id="site-input" dir="ltr" autocomplete="off" autocapitalize="none" spellcheck="false" placeholder="instagram.com, github.com">
        <button type="submit" class="btn primary" id="site-go" data-i18n="sites_go"></button>
      </form>
      <div class="picks" id="site-picks"></div>
      <div class="sites" id="site-results" aria-live="polite"></div>
    </section>

    <section class="view" id="view-configs" hidden>
      <header class="page"><h1 data-i18n="cfg_title"></h1><p data-i18n="cfg_sub"></p></header>
      <label class="field"><span data-i18n="cfg_label"></span>
        <textarea id="cfg-input" dir="ltr" rows="5" spellcheck="false" placeholder="vless://uuid@example.com:443?security=reality&amp;sni=example.com#name"></textarea></label>
      <div class="row">
        <button type="button" class="btn primary" id="cfg-opt" data-i18n="cfg_opt"></button>
        <button type="button" class="btn" id="cfg-test" data-i18n="cfg_test"></button>
        <label class="check"><input type="checkbox" id="cfg-insecure"><span data-i18n="cfg_insecure"></span></label>
        <p class="scan-line" id="cfg-line" role="status"></p>
      </div>
      <section id="cfg-list" hidden>
        <div class="head"><h2 id="cfg-count"></h2>
          <div class="row"><button type="button" class="btn quiet" id="cfg-retest" data-i18n="cfg_retest"></button><button type="button" class="btn quiet" id="cfg-copy-ok" data-i18n="cfg_copy_ok" hidden></button></div></div>
        <div class="scroll"><table class="tbl" id="cfg-table"></table></div>
        <p class="note" data-i18n="cfg_note"></p>
      </section>
      <section id="cfg-out" hidden>
        <div class="head"><h2 data-i18n="cfg_out"></h2><div class="seg" id="cfg-tabs" role="group" data-i18n-label="cfg_out"></div></div>
        <ul class="changes" id="cfg-changes" dir="ltr"></ul>
        <div class="code"><button type="button" class="btn" id="cfg-copy" data-i18n="copy"></button><pre id="cfg-code" dir="ltr" tabindex="0"></pre></div>
      </section>
    </section>

    <section class="view" id="view-server" hidden>
      <header class="page"><h1 data-i18n="srv_title"></h1><p data-i18n="srv_sub"></p></header>
      <section>
        <div class="head"><h2 data-i18n="plan"></h2>
          <label class="field inline"><span data-i18n="plan_source"></span><select id="plan-preset"></select></label></div>
        <div class="grid4">
          <label class="field"><span data-i18n="plan_sni"></span><input type="text" dir="ltr" id="plan-sni"></label>
          <label class="field"><span data-i18n="plan_len"></span><input type="text" dir="ltr" id="plan-len"></label>
          <label class="field"><span data-i18n="plan_int"></span><input type="text" dir="ltr" id="plan-int"></label>
          <label class="field"><span data-i18n="plan_doh"></span><input type="text" dir="ltr" id="plan-doh"></label>
        </div>
        <div class="checks">
          <label class="check"><input type="checkbox" id="plan-frag"><span data-i18n="plan_frag"></span></label>
          <label class="check"><input type="checkbox" id="plan-mux"><span data-i18n="plan_mux"></span></label>
          <label class="check"><input type="checkbox" id="plan-noudp"><span data-i18n="plan_noudp"></span></label>
          <label class="check"><input type="checkbox" id="plan-443"><span data-i18n="plan_443"></span></label>
          <label class="check"><input type="checkbox" id="plan-bbr"><span data-i18n="plan_bbr"></span></label>
        </div>
        <ul class="prose" id="plan-actions"></ul>
      </section>

      <section>
        <div class="head"><h2 data-i18n="target"></h2><div class="seg" id="srv-mode" role="group" data-i18n-label="target"><button type="button" data-mode="api" data-i18n="mode_api"></button><button type="button" data-mode="ssh" data-i18n="mode_ssh"></button></div></div>

        <div id="mode-api">
          <div class="grid4">
            <label class="field"><span data-i18n="panel_type"></span>
              <select id="panel-type">
                <option value="3x-ui">3x-ui / x-ui (Sanaei)</option><option value="marzban">Marzban</option><option value="marzneshin">Marzneshin</option>
                <option value="pasarguard">PasarGuard</option><option value="hiddify">Hiddify Manager</option><option value="xray">Xray JSON</option><option value="singbox">sing-box JSON</option>
              </select></label>
            <label class="field wide" data-for="net"><span data-i18n="panel_url"></span><input type="text" dir="ltr" id="panel-url" placeholder="https://panel.example.com:2053"></label>
            <label class="field" data-for="marzneshin"><span data-i18n="panel_backend"></span><input type="text" dir="ltr" id="panel-backend" placeholder="xray"></label>
          </div>
          <div class="grid4" data-for="net">
            <label class="field" data-for="login"><span data-i18n="panel_user"></span><input type="text" dir="ltr" id="panel-user" autocomplete="off"></label>
            <label class="field" data-for="login"><span data-i18n="panel_pass"></span><input type="password" dir="ltr" id="panel-pass" autocomplete="off"></label>
            <label class="field"><span id="panel-token-label"></span><input type="password" dir="ltr" id="panel-token" autocomplete="off"></label>
            <label class="field" data-for="3x-ui"><span data-i18n="panel_2fa"></span><input type="text" dir="ltr" id="panel-2fa" autocomplete="off"></label>
          </div>
          <label class="field" data-for="raw"><span data-i18n="panel_raw"></span><textarea id="panel-raw" dir="ltr" rows="7" spellcheck="false" placeholder='{"inbounds":[],"outbounds":[]}'></textarea></label>
          <div class="checks">
            <label class="check" data-for="net"><input type="checkbox" id="panel-insecure"><span data-i18n="insecure"></span></label>
            <label class="check" data-for="rebind"><input type="checkbox" id="panel-rebind"><span data-i18n="panel_rebind"></span></label>
          </div>
          <div class="row">
            <button type="button" class="btn primary" id="panel-preview" data-i18n="preview"></button>
            <button type="button" class="btn" id="panel-apply" data-i18n="apply" disabled></button>
            <p class="scan-line" id="panel-line" role="status"></p>
          </div>
        </div>

        <div id="mode-ssh" hidden>
          <div class="grid4">
            <label class="field"><span data-i18n="ssh_host"></span><input type="text" dir="ltr" id="ssh-host" placeholder="203.0.113.10"></label>
            <label class="field"><span data-i18n="ssh_user"></span><input type="text" dir="ltr" id="ssh-user" value="root"></label>
            <label class="field"><span data-i18n="ssh_port"></span><input type="number" dir="ltr" id="ssh-port" value="22" min="1" max="65535"></label>
            <label class="field"><span data-i18n="ssh_key"></span><input type="text" dir="ltr" id="ssh-key" placeholder="~/.ssh/id_ed25519"></label>
          </div>
          <div class="checks">
            <label class="check"><input type="checkbox" id="vps-sysctl" checked><span data-i18n="vps_sysctl"></span></label>
            <label class="check"><input type="checkbox" id="vps-panels" checked><span data-i18n="vps_panels"></span></label>
            <label class="check"><input type="checkbox" id="vps-restart" checked><span data-i18n="vps_restart"></span></label>
            <label class="check"><input type="checkbox" id="vps-fastly"><span data-i18n="vps_fastly"></span></label>
          </div>
          <div class="row">
            <button type="button" class="btn primary" id="vps-dry" data-i18n="vps_dry"></button>
            <button type="button" class="btn" id="vps-run" data-i18n="vps_run"></button>
            <button type="button" class="btn quiet" id="vps-gen" data-i18n="vps_gen"></button>
            <button type="button" class="btn quiet" id="vps-dl" data-i18n="vps_dl"></button>
            <p class="scan-line" id="vps-line" role="status"></p>
          </div>
        </div>
      </section>

      <section id="srv-out" hidden>
        <div class="head"><h2 id="srv-out-title"></h2><button type="button" class="btn quiet" id="srv-copy-json" data-i18n="copy_json" hidden></button></div>
        <ul class="changes" id="srv-changes" dir="ltr"></ul>
        <div class="code"><button type="button" class="btn" id="srv-copy" data-i18n="copy"></button><pre id="srv-code" dir="ltr" tabindex="0"></pre></div>
      </section>

      <section>
        <h2 data-i18n="backups"></h2>
        <div class="scroll" id="backups"></div>
      </section>
    </section>

    <section class="view" id="view-history" hidden>
      <header class="page"><h1 data-i18n="hist_title"></h1><p data-i18n="hist_sub"></p></header>
      <form class="monitor" id="mon-form">
        <div><h2 data-i18n="mon_title"></h2><p id="mon-line" role="status"></p></div>
        <label class="field inline"><span data-i18n="mon_every"></span><select id="mon-every"></select></label>
        <button type="submit" class="btn" id="mon-toggle"></button>
        <ul class="events" id="mon-events"></ul>
      </form>
      <div class="head">
        <label class="field inline"><span data-i18n="hist_operator"></span><select id="hist-operator"></select></label>
        <label class="btn" for="hist-import" data-i18n="hist_import" tabindex="0" role="button" id="hist-import-label"></label>
        <input type="file" id="hist-import" accept=".json,application/json" multiple hidden>
      </div>
      <div class="cols" id="charts">
        <figure><figcaption data-i18n="chart_score"></figcaption><div class="plot" id="chart-score"></div></figure>
        <figure><figcaption data-i18n="chart_speed"></figcaption><div class="plot" id="chart-speed"></div></figure>
      </div>
      <section id="cmp" hidden>
        <div class="head"><h2 id="cmp-title"></h2><button type="button" class="btn quiet" id="cmp-close" data-i18n="close"></button></div>
        <div class="scroll"><table class="tbl" id="cmp-table"></table></div>
        <div class="cols" id="cmp-lists"></div>
      </section>
      <section>
        <div class="head"><h2 data-i18n="hist_list"></h2><div class="row"><span class="note" id="cmp-hint"></span><button type="button" class="btn" id="cmp-go" data-i18n="cmp_go" disabled></button></div></div>
        <div class="scroll" id="hist-list"></div>
      </section>
    </section>
  </main>
</div>

<dialog id="ask"><form method="dialog"><h2 id="ask-title"></h2><p id="ask-body"></p><div class="row"><button class="btn danger" value="yes" id="ask-yes"></button><button class="btn" value="no" data-i18n="cancel" autofocus></button></div></form></dialog>
<dialog id="qr"><form method="dialog"><h2 id="qr-name"></h2><svg id="qr-svg" role="img"></svg><p data-i18n="qr_hint"></p><div class="row"><button class="btn" value="no" data-i18n="close"></button></div></form></dialog>
<div class="tip" id="tip" hidden></div>
<div class="toast" id="toast" role="status"></div>
<script src="/app.js"></script>
</body>
</html>
`
