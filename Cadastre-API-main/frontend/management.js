"use strict";
async function change(path, method, v) {
  await api(path, method, v);
  await card(selected.id);
}
const dictionaryNames = {
  regions: "Регионы",
  districts: "Районы",
  settlements: "Населённые пункты",
  land_categories: "Категории земель",
  land_purposes: "Целевые назначения",
  ownership_types: "Формы собственности",
  right_types: "Виды права",
  owner_types: "Типы правообладателей",
  encumbrance_types: "Типы обременений",
  document_types: "Типы документов",
};
const parentNames = {
  districts: "regions",
  settlements: "districts",
  land_purposes: "land_categories",
};
const boolPairs = pairs({ true: "Да", false: "Нет" });
let dictKey = "regions",
  ownerRows = [],
  accountRows = [],
  searchName = "",
  auditQuery = {},
  auditID = 0;
function localTable(headers, rows) {
  const el = $("#local");
  function draw(n) {
    el.innerHTML =
      table(headers, rows.slice((n - 1) * 15, n * 15)) +
      pager(n, rows.length, 15, "local");
  }
  actions.local = (n) => draw(+n);
  draw(1);
}
async function dict() {
  D = await api("dictionaries");
  const key = dictKey,
    pt = parentNames[key];
  render(
    "dict",
    "Справочники",
    `<div class="box stack">${sel("Раздел", "group", pairs(dictionaryNames), key, true, null)}<p class="muted">Демонстрационный набор. Отключённые значения сохраняются в старых записях.</p><div id="local" class="stack"></div></div>`,
    btn("Новое значение", "dictEdit", "primary", "plus"),
  );
  $("[name=group]").onchange = (e) => {
    dictKey = e.target.value;
    dict().catch(report);
  };
  localTable(
    ["ID", "Значение", "Зависимость", "Доступно", "Действие"],
    D[key].map((x) => [
      x.id,
      esc(x.name),
      pt ? esc(lookup(pt, x.parent_id)) : x.temporary ? "Со сроком" : "",
      x.active ? "Да" : "Нет",
      btn("Изменить", "dictEdit:" + x.id, "small"),
    ]),
  );
}
function dictEdit(id) {
  const key = dictKey,
    pt = parentNames[key],
    d = D[key].find((x) => x.id == id) || {};
  popup(
    dictionaryNames[key],
    field("Название", "name", d.name) +
      (!id && pt ? sel(dictionaryNames[pt], "parent_id", activeList(pt)) : "") +
      (!id && key === "right_types"
        ? sel("Требует дат", "temporary", boolPairs, "false", true, null)
        : "") +
      sel(
        "Доступно для выбора",
        "active",
        boolPairs,
        d.active ?? true,
        true,
        null,
      ),
    async (v) => {
      if (v.parent_id) v.parent_id = +v.parent_id;
      if (v.temporary) v.temporary = v.temporary === "true";
      v.active = v.active === "true";
      if (id && !v.active && !confirm("Отключить значение?"))
        throw Error("Операция отменена");
      await api(
        "dictionaries/" + key + (id ? "/" + id : ""),
        id ? "PUT" : "POST",
        v,
      );
      await dict();
    },
  );
}
async function owners() {
  ownerRows = await api("owners?q=" + encodeURIComponent(searchName));
  render(
    "owners",
    "Правообладатели",
    `<section class="box stack"><form class="row" id="ownerSearch"><input name="q" class="grow" aria-label="Имя или название" placeholder="Имя или название" value="${esc(searchName)}">${submit("Найти")}${btn("Сбросить", "ownerReset")}</form><div class="stack" id="local"></div></section>`,
    btn("Добавить", "ownerEdit", "primary", "plus"),
  );
  form($("#ownerSearch"), (v) => {
    searchName = v.q;
    return owners();
  });
  localTable(
    ["Имя или организация", "Тип", "Дата изменения", "Участки", "Действие"],
    ownerRows.map((x) => [
      esc(x.name),
      esc(lookup("owner_types", x.type_id)),
      when(x.updated_at),
      btn("Участки", "linked:" + x.id, "link"),
      btn("Изменить", "ownerEdit:" + x.id, "small"),
    ]),
  );
}
function ownerEdit(id) {
  const x = ownerRows.find((x) => x.id == id) || {};
  popup(
    "Правообладатель",
    field("Вымышленное имя или организация", "name", x.name) +
      sel("Тип", "type_id", activeList("owner_types"), x.type_id),
    async (v) => {
      v.type_id = +v.type_id;
      await api("owners" + (id ? "/" + id : ""), id ? "PUT" : "POST", v);
      searchName = "";
      await owners();
    },
  );
}
async function linked(id) {
  const rows = await api("owners/" + id + "/plots");
  render(
    "owners",
    ownerRows.find((x) => x.id == id).name,
    '<div class="box stack" id="local"></div>',
    btn("К владельцам", "owners"),
  );
  localTable(
    ["Номер", "Адрес", "м²", "Статус"],
    rows.map((x) => [
      btn(x.number, "card:" + x.id, "link"),
      esc(x.address),
      fmt(x.area),
      badge(x.status),
    ]),
  );
}
async function users() {
  accountRows = await api("users");
  render(
    "users",
    "Пользователи",
    '<section id="local" class="box stack"></section>',
  );
  localTable(
    ["Логин", "Почта", "Роль", "Статус", "Действие"],
    accountRows.map((x) => [
      esc(x.login),
      esc(x.email),
      role[x.role],
      x.blocked ? badge("blocked") : badge("active"),
      x.id === me.id ? "Вы" : btn("Доступ", "access:" + x.id, "small"),
    ]),
  );
}
function access(id) {
  const u = accountRows.find((x) => x.id == id);
  popup(
    "Доступ · " + u.login,
    sel("Роль", "role", pairs(role), u.role, true, null) +
      sel("Блокировка", "blocked", boolPairs, u.blocked, true, null),
    async (v) => {
      if (!confirm("Изменить доступ и завершить сессии пользователя?"))
        throw Error("Отменено");
      await api("users/" + id, "PATCH", {
        role: v.role,
        blocked: v.blocked === "true",
      });
      await users();
    },
  );
}
const events = {
  area: "Изменение площади",
  cost: "Изменение стоимости",
  geometry: "Изменение границ",
  status: "Изменение статуса",
  edit: "Редактирование",
  create: "Создание",
  register: "Регистрация аккаунта",
  access: "Изменение доступа",
  seed: "Демонстрационные данные",
  transfer: "Смена владельца",
  split: "Разделение",
  merge: "Объединение",
  archive: "Архивирование",
  restore: "Восстановление",
  document_create: "Добавление документа",
  document_edit: "Изменение документа",
  encumbrance_add: "Обременение",
  encumbrance_release: "Снятие обременения",
  dictionary: "Справочник",
  owner: "Правообладатель",
};
async function historyPage(page = 1) {
  const q = new URLSearchParams({ ...auditQuery, page }),
    id = auditID;
  const rows = await api((id ? "plots/" + id + "/history" : "audit") + "?" + q);
  const accounts = id ? [] : await api("users");
  render(
    id ? back : "audit",
    id ? "История участка №" + id : "Журнал операций",
    `<section class="box stack"><form id="audit" class="stack"><div class="fields">${
      id
        ? ""
        : sel(
            "Пользователь",
            "user_id",
            accounts.map((u) => ({ id: u.id, name: u.login })),
            auditQuery.user_id,
            false,
          ) +
          field(
            "ID участка",
            "plot_id",
            auditQuery.plot_id,
            "number",
            'min="1"',
          )
    }${sel("Операция", "action", pairs(events), auditQuery.action, false)}${field("Дата", "date", auditQuery.date, "date", "")}</div><div class="row">${submit("Применить")}${btn("Сбросить", "auditReset")}</div></form>${table(
      ["Время", "Пользователь", "Операция", "Объект", "Изменения"],
      rows.map((a) => [
        when(a.created_at),
        esc(a.login),
        esc(events[a.action] || a.action) +
          (a.entity === "land_plots" && a.old_data
            ? ["area", "cost", "geometry", "status"]
                .filter(
                  (k) =>
                    JSON.stringify(a.old_data[k]) !==
                    JSON.stringify(a.new_data[k]),
                )
                .map((k) => "<br><small>" + events[k] + "</small>")
                .join("")
            : ""),
        esc(a.entity) + " #" + a.entity_id,
        "<details><summary>До и после</summary><pre>" +
          esc(JSON.stringify({ До: a.old_data, После: a.new_data }, null, 2)) +
          "</pre></details>",
      ]),
    )}<div class="row">${page > 1 ? btn("Назад", "auditPage:" + (page - 1)) : ""}<span>Страница ${page}</span>${rows.length === 50 ? btn("Далее", "auditPage:" + (page + 1)) : ""}</div></section>`,
    id ? btn("К карточке", "card:" + id) : "",
  );
  form($("#audit"), (v) => {
    auditQuery = v;
    return historyPage();
  });
}
Object.assign(actions, {
  dict,
  dictEdit,
  owners,
  ownerEdit,
  linked,
  users,
  access,
  ownerReset: () => {
    searchName = "";
    return owners();
  },
  audit: () => {
    auditID = 0;
    auditQuery = {};
    return historyPage();
  },
  history: (id) => {
    auditID = id;
    auditQuery = {};
    return historyPage();
  },
  auditPage: (n) => historyPage(+n),
  auditReset: () => {
    auditQuery = {};
    return historyPage();
  },
  transfer: async (id) => {
    const list = await api("owners");
    popup(
      "Сменить правообладателя",
      sel(
        "Новый правообладатель",
        "owner_id",
        list.filter((x) => x.id !== selected.owner_id),
      ),
      async (v) => {
        if (!confirm("Подтвердить смену правообладателя?"))
          throw Error("Отменено");
        await change("plots/" + id + "/owner", "PATCH", {
          owner_id: +v.owner_id,
        });
      },
    );
  },
  archiveOne: (id) =>
    popup("Архивирование", field("Причина", "reason"), async (v) => {
      if (!confirm("Перенести запись в архив?")) throw Error("Отменено");
      await change("plots/" + id, "DELETE", v);
    }),
  restore: async (id) => {
    if (confirm("Восстановить запись?")) {
      await change("plots/" + id + "/restore", "POST");
      notify("Запись восстановлена");
    }
  },
  document: (id) => {
    const d = selected.documents.find((x) => x.id == id) || {};
    popup(
      "Реквизиты документа",
      sel("Тип", "type_id", activeList("document_types"), d.type_id) +
        field("Номер", "number", d.number) +
        field("Дата выдачи", "issued", d.issued, "date") +
        field("Орган выдачи", "issuer", d.issuer) +
        field("Описание", "description", d.description, "text", ""),
      (v) =>
        change("documents" + (id ? "/" + id : ""), id ? "PUT" : "POST", {
          ...v,
          type_id: +v.type_id,
          plot_id: selected.id,
        }),
    );
  },
  restrict: () =>
    popup(
      "Обременение",
      sel("Тип", "type_id", activeList("encumbrance_types")) +
        field("Описание", "description") +
        field("Основание", "basis") +
        field("Начало", "start_date", "", "date") +
        field("Окончание", "end_date", "", "date", ""),
      (v) =>
        change("encumbrances", "POST", {
          ...v,
          type_id: +v.type_id,
          plot_id: selected.id,
        }),
    ),
  release: async (id) => {
    if (confirm("Снять обременение?")) {
      await change("encumbrances/" + id + "/release", "PATCH");
      notify("Обременение снято");
    }
  },
});
