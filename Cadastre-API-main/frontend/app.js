"use strict";
const $ = (s, base = document) => base.querySelector(s),
  $$ = (s, base = document) => Array.from(base.querySelectorAll(s));
const esc = (v) =>
  String(v ?? "").replace(
    /[&<>"']/g,
    (c) =>
      ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[
        c
      ],
  );
const fmt = (n) =>
    Number(n).toLocaleString("ru-RU", { maximumFractionDigits: 6 }),
  when = (t) => (t ? new Date(t).toLocaleString("ru-RU") : "Нет");
const paths = {
  home: "M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z",
  list: "M3 4h18v16H3zM3 9h18M3 14h18M9 9v11",
  map: "M3 5l6-2 6 2 6-2v16l-6 2-6-2-6 2zM9 3v16m6-14v16",
  people:
    "M15 21v-2a6 6 0 0 0-12 0v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8M16 4q6 3 0 6m1 4q5 1 4 7",
  box: "M3 4h18v5H3zM5 9v11h14V9m-9 5h4",
  clock: "M12 3a9 9 0 1 0 .1 0M12 7v5l4 2",
  book: "M5 3h14v18H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2M3 19q0-2 2-2h14M8 8h7",
  code: "M7 7l-5 5 5 5m10-10 5 5-5 5m-3-14-4 18",
  logout: "M10 4H4v16h6m-1-8h12l-5-5m5 5-5 5",
  plus: "M12 4v16M4 12h16",
  menu: "M3 5h18M3 12h18M3 19h18",
  money: "M4 5h16M4 10h16M12 10v11",
  user: "M12 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8M4 21a8 8 0 0 1 16 0",
};
const icon = (k) =>
  `<svg class="ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${paths[k]}"/></svg>`;
const brand = `<div class="brand"><svg viewBox="0 0 40 40"><rect width="40" height="40" rx="12" fill="#096958"/><path d="M7 15 20 8l13 7-13 7zM7 21l13 7 13-7M7 27l13 7 13-7" fill="none" stroke="#fff" stroke-width="2.2" stroke-linejoin="round"/></svg><div>Cadastre<small>Земельный реестр</small></div></div>`;
let me,
  D,
  staff,
  admin,
  busy = 0,
  timer,
  current = "home",
  filters = {},
  page = 1,
  back = "list",
  mapFocus = 0;
const role = {
  user: "Пользователь",
  registrar: "Регистратор",
  admin: "Администратор",
};
const statusNames = {
  registered: "Зарегистрирован",
  draft: "Черновик",
  archived: "Архивирован",
  active: "Действует",
  scheduled: "Ожидается",
  released: "Снято",
  expired: "Истекло",
  blocked: "Заблокирован",
};
const badge = (s) =>
  `<span class="tag ${esc(s)}">${esc(statusNames[s] || s)}</span>`;
const btn = (label, action, cls = "", key = "") =>
  `<button type="button" data-do="${esc(action)}" class="${cls}">${key ? icon(key) : ""}${esc(label)}</button>`;
const field = (label, k, v = "", t = "text", extra = "required") =>
  `<label>${esc(label)}<input name="${k}" type="${t}" value="${esc(v)}" ${extra}></label>`;
const opts = (list, val, blank = "Выберите") =>
  (blank === null ? "" : `<option value="">${esc(blank)}</option>`) +
  list
    .map(
      (x) =>
        `<option value="${esc(x.id)}" ${String(x.id) === String(val) ? "selected" : ""}>${esc(x.name)}${x.active === false ? " (отключено)" : ""}</option>`,
    )
    .join("");
const pairs = (obj) => Object.entries(obj).map(([id, name]) => ({ id, name }));
const sel = (
  label,
  k,
  list,
  val = "",
  required = true,
  blank = required ? "Выберите" : "Все",
) =>
  `<label>${esc(label)}<select name="${k}" ${required ? "required" : ""}>${opts(list, val, blank)}</select></label>`;
const table = (headers, rows) =>
  rows.length
    ? `<div class="scroll"><table><thead><tr>${headers.map((x) => "<th>" + esc(x) + "</th>").join("")}</tr></thead><tbody>${rows.map((row) => "<tr>" + row.map((x) => "<td>" + x + "</td>").join("") + "</tr>").join("")}</tbody></table></div>`
    : '<p class="empty">Нет записей</p>';
const facts = (obj) =>
  '<div class="facts">' +
  Object.entries(obj)
    .map(
      ([k, v]) =>
        `<div class="fact"><small>${esc(k)}</small>${esc(v ?? "Нет")}</div>`,
    )
    .join("") +
  "</div>";
function notify(msg, error = false) {
  let t = $("#toast");
  clearTimeout(timer);
  t.className = error ? "err" : "";
  t.textContent = msg;
  t.hidden = false;
  timer = setTimeout(() => (t.hidden = true), 4300);
}
function report(e) {
  if ($("#modal").open && $("#modal .err"))
    $("#modal .err").textContent = e.message;
  else notify(e.message, true);
}
async function api(path, method = "GET", data) {
  $("#busy").hidden = false;
  busy++;
  try {
    const headers = { "Content-Type": "application/json" };
    if (sessionStorage.token)
      headers.Authorization = "Bearer " + sessionStorage.token;
    const res = await fetch("/api/" + path, {
      method,
      headers,
      body: data === undefined ? undefined : JSON.stringify(data),
    });
    if (res.status === 204) return;
    if (res.ok && res.headers.get("content-type")?.includes("text/csv"))
      return res.blob();
    const v = await res.json();
    if (!res.ok) {
      if (res.status === 401 && sessionStorage.token) {
        reset();
        login();
      }
      throw Error(v.error || "Ошибка запроса");
    }
    return v;
  } finally {
    if (!--busy) $("#busy").hidden = true;
  }
}
function reset() {
  sessionStorage.removeItem("token");
  me = null;
  filters = {};
  page = 1;
  back = "list";
  mapFocus = 0;
  selected = null;
  ownerRows = [];
  accountRows = [];
  searchName = "";
  auditQuery = {};
  auditID = 0;
  actions.local = () => {};
  D = null;
  staff = admin = false;
  $("#modal").close();
}
function form(el, fn) {
  el.onsubmit = async (ev) => {
    ev.preventDefault();
    const buttons = $$("[type=submit]", el);
    if (buttons.some((b) => b.disabled)) return;
    buttons.forEach((b) => (b.disabled = true));
    try {
      await fn(Object.fromEntries(new FormData(el)), el);
    } catch (e) {
      report(e);
    } finally {
      buttons.forEach((b) => (b.disabled = false));
    }
  };
}
const submit = (s = "Сохранить") =>
  `<button class="primary" type="submit">${esc(s)}</button>`;
function popup(title, html, fn) {
  const d = $("#modal");
  d.innerHTML = `<form class="stack"><h2>${esc(title)}</h2>${html}<div class="err" role="alert"></div><div class="row">${btn("Отмена", "close")}${submit()}</div></form>`;
  d.showModal();
  form($("form", d), async (v) => {
    await fn(v);
    d.close();
    notify("Изменения сохранены");
  });
}
function login(reg = false) {
  $("#root").innerHTML =
    `<main class="auth"><div class="box stack">${brand}<h1>${reg ? "Регистрация" : "Вход в систему"}</h1><form class="stack">${field(reg ? "Логин" : "Логин или почта", "login", "", "text", 'required autocomplete="username"')}${reg ? field("Электронная почта", "email", "", "email") : ""}${field("Пароль", "password", "", "password", 'required minlength="8" autocomplete="' + (reg ? "new" : "current") + '-password"')}${submit(reg ? "Создать аккаунт" : "Войти")}</form>${btn(reg ? "Уже есть аккаунт? Войти" : "Зарегистрироваться", reg ? "login" : "reg", "link")}<small>Учебная система Satbayev University. Используйте только вымышленные данные.</small></div></main>`;
  form($(".auth form"), async (v) => {
    if (reg) {
      await api("auth/register", "POST", v);
      login();
      notify("Аккаунт создан. Выполните вход");
      return;
    }
    const r = await api("auth/login", "POST", v);
    sessionStorage.token = r.token;
    await start();
  });
}
async function start() {
  if (!sessionStorage.token) return login();
  me = await api("auth/me");
  admin = me.role === "admin";
  staff = me.role !== "user";
  D = await api("dictionaries");
  const menu = [
    ["home", "Обзор", "home"],
    ["list", "Реестр участков", "list"],
    ["map", "Карта", "map"],
    ...(staff
      ? [
          ["owners", "Правообладатели", "people"],
          ["archive", "Архив", "box"],
        ]
      : []),
    ...(admin
      ? [
          ["dict", "Справочники", "book"],
          ["users", "Пользователи", "user"],
          ["audit", "Журнал операций", "clock"],
        ]
      : []),
  ];
  $("#root").innerHTML =
    `<aside class="side">${brand}<nav>${menu.map(([a, l, i]) => btn(l, a, "", i)).join("")}<hr><a href="/swagger" target="_blank" rel="noopener">${icon("code")}Swagger API</a></nav><footer><small>Учебные данные<br>Satbayev University</small>${btn("Выйти", "logout", "", "logout")}${btn("Закрыть меню", "hide", "menuClose")}</footer></aside><div class="shell"><header class="top">${btn("Меню", "menu", "mobile", "menu")}<span class="muted">Казахстан &nbsp; / &nbsp; Земельный кадастр</span><button data-do="profile" class="profile"><span class="avatar">${esc(me.login[0].toUpperCase())}</span><span>${esc(me.login)}<br><small>${role[me.role]}</small></span></button></header><main class="content"></main></div>`;
  await home();
}
function render(key, title, html, actions = "") {
  current = key;
  $$(".side nav button").forEach((b) =>
    b.classList.toggle("on", b.dataset.do === key),
  );
  $(".content").innerHTML =
    `<div class="title"><h1>${esc(title)}</h1><div class="row noPrint">${actions}</div></div>${html}`;
  window.scrollTo(0, 0);
}
const color = (i) =>
  ["#087f70", "#3675c1", "#c77c1a", "#7c59ad", "#518632", "#148cae", "#c45260"][
    i % 7
  ];
async function home() {
  const s = await api("statistics");
  const metrics = [
    ["Действующие участки", s.registered, "map"],
    ["Общая площадь", fmt(s.area) + " м²", "list"],
    ["Стоимость", fmt(s.cost) + " ₸", "money"],
    ["Правообладатели", s.owners, "people"],
    ["С обременением", s.encumbered, "clock"],
    ["В архиве", s.archived, "box"],
  ];
  const groups = {
    region: "По регионам",
    category: "По категориям земель",
    ownership: "По форме собственности",
    right_name: "По виду права",
  };
  render(
    "home",
    "Обзор реестра",
    `<div class="stack"><div class="metrics">${metrics.map(([t, n, i]) => `<section class="metric"><div class="row muted">${t}${icon(i)}</div><b>${n}</b></section>`).join("")}</div><div class="charts">${Object.entries(
      groups,
    )
      .map(
        ([k, t]) =>
          `<section class="box"><h2>${t}</h2><div class="bars">${s[k].map(({ name, n }, i) => `<div><div class="row"><span>${esc(name)}</span><b>${n}</b></div><div class="track"><i style="width:${(100 * n) / s.registered}%;background:${color(i)}"></i></div></div>`).join("") || "Нет данных"}</div></section>`,
      )
      .join("")}</div></div>`,
    btn("Карта", "map", "", "map") +
      btn("Открыть реестр", "list", "primary", "list"),
  );
}
const actions = {
  login: () => login(),
  reg: () => login(true),
  close: () => $("#modal").close(),
  menu: () => $(".side").classList.add("open"),
  hide: () => {},
  home,
  profile: () =>
    render(
      "profile",
      "Профиль",
      '<div class="box">' +
        facts({ Логин: me.login, Почта: me.email, Роль: role[me.role] }) +
        "</div>",
      btn("Выйти на всех устройствах", "logout"),
    ),
  logout: async () => {
    try {
      await api("auth/logout", "POST");
    } finally {
      reset();
      login();
    }
  },
};
document.addEventListener("click", async (e) => {
  const b = e.target.closest("[data-do]");
  if (!b) return;
  $(".side")?.classList.remove("open");
  const [op, ...args] = b.dataset.do.split(":");
  try {
    await actions[op](...args);
  } catch (err) {
    report(err);
  }
});
window.addEventListener("DOMContentLoaded", () =>
  start().catch((e) => {
    login();
    report(e);
  }),
);
