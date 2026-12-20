"use strict";
const refs = {
  region_id: ["Регион", "regions"],
  district_id: ["Район", "districts", "region_id"],
  settlement_id: ["Населённый пункт", "settlements", "district_id"],
  category_id: ["Категория", "land_categories"],
  purpose_id: ["Назначение", "land_purposes", "category_id"],
  ownership_id: ["Собственность", "ownership_types"],
  right_id: ["Вид права", "right_types"],
};
const activeList = (k) => D[k].filter((x) => x.active);
const lookup = (k, id) => D[k].find((x) => x.id == id)?.name || "Нет";
function referenceFields(p, req) {
  return Object.entries(refs)
    .map(([k, [label, dict, parent]]) =>
      sel(
        label,
        k,
        D[dict].filter(
          (x) =>
            (!req || x.active || x.id == p[k]) &&
            (!parent || x.parent_id == p[parent]),
        ),
        p[k],
        req,
      ),
    )
    .join("");
}
function bindRefs(f, required) {
  for (const [k, [, dict, parent]] of Object.entries(refs))
    if (parent)
      f.elements[parent].addEventListener("change", () => {
        const el = f.elements[k];
        el.innerHTML = opts(
          D[dict].filter(
            (x) =>
              (!required || x.active) &&
              x.parent_id == f.elements[parent].value,
          ),
          "",
          required ? "Выберите" : "Все",
        );
        el.dispatchEvent(new Event("change"));
      });
}
function pager(n, total, size, action) {
  return `<div class="row"><small>Записей: ${total} · Страница ${n} из ${Math.max(1, Math.ceil(total / size))}</small><div class="row">${n > 1 ? btn("Назад", action + ":" + (n - 1), "small") : ""}${n * size < total ? btn("Далее", action + ":" + (n + 1), "small") : ""}</div></div>`;
}
function params(view) {
  const f = { ...filters };
  if (view === "archive") f.status = "archived";
  return new URLSearchParams(f);
}
async function registry(view = "list") {
  const archive = view === "archive",
    map = view === "map",
    q = params(view);
  if (page > 1 && view !== back) page = 1;
  q.set("page", page);
  const r = await api((map ? "plots/geojson?" : "plots?") + q);
  if (!map && page > 1 && r.items.length === 0) {
    page = 1;
    return registry(view);
  }
  back = view;
  const yesNo = pairs({ true: "Да", false: "Нет" }),
    ranges = ["min_area", "max_area", "min_cost", "max_cost"]
      .map((k, i) =>
        field(
          [
            "Площадь от, м²",
            "Площадь до, м²",
            "Стоимость от, ₸",
            "Стоимость до, ₸",
          ][i],
          k,
          filters[k],
          "number",
          'min="0" step=".01"',
        ),
      )
      .join("");
  const sort =
    sel(
      "Сортировка",
      "sort",
      pairs({
        number: "Номер",
        area: "Площадь",
        cost: "Стоимость",
        registered_at: "Дата регистрации",
      }),
      filters.sort || "number",
      true,
      null,
    ) +
    sel(
      "Порядок",
      "order",
      pairs({ asc: "По возрастанию", desc: "По убыванию" }),
      filters.order || "asc",
      true,
      null,
    );
  const search = `<form id="filters" class="box stack"><div class="row"><input class="grow" name="q" aria-label="Поиск" placeholder="Кадастровый номер или адрес" value="${esc(filters.q)}">${submit("Найти")}${btn("Сбросить", "clear")}${btn("CSV", "csv")}</div><details><summary>Фильтры и сортировка · ${Object.keys(filters).filter((k) => !["sort", "order", "q"].includes(k)).length}</summary><div class="fields">${referenceFields(filters, false)}${ranges}${sel("Делимый", "divisible", yesNo, filters.divisible, false)}${sel("С обременением", "encumbered", yesNo, filters.encumbered, false)}${staff ? field("Правообладатель", "owner", filters.owner, "text", "") : ""}${staff && !archive ? sel("Статус", "status", pairs({ registered: "Зарегистрирован", draft: "Черновик", archived: "Архивирован" }), filters.status, false, "Без архива") : ""}${sort}</div><div class="actions">${submit("Применить")}</div></details></form>`;
  const list = map
    ? `<h2>Участки на карте · ${r.features.length}</h2><small class="muted">${r.features.length ? "Нажмите на число, чтобы приблизить группу участков, или на контур, чтобы открыть карточку." : "Нет участков по выбранным условиям."}</small><div id="map" class="map"></div><div id="legend" class="legend"></div>`
    : table(
        [
          "Кадастровый номер",
          "Адрес",
          "Площадь, м²",
          "Стоимость, ₸",
          "Статус",
          ...(staff ? ["Правообладатель"] : []),
        ],
        r.items.map((p) => [
          btn(p.number, "card:" + p.id, "link nowrap"),
          esc(p.settlement) + ", " + esc(p.address),
          fmt(p.area),
          fmt(p.cost),
          badge(p.status),
          ...(staff ? [esc(p.owner_name)] : []),
        ]),
      ) + pager(page, r.total, r.size, "page");
  render(
    view,
    archive ? "Архив" : map ? "Кадастровая карта" : "Реестр участков",
    `<div class="stack">${search}<section class="box stack">${list}</section></div>`,
    btn(
      map ? "Реестр" : "Карта",
      map ? "list" : archive ? "archiveMap" : "map",
      "",
      map ? "list" : "map",
    ) +
      (staff && !archive
        ? btn("Объединить", "merge") +
          btn("Новый участок", "edit", "primary", "plus")
        : ""),
  );
  const f = $("#filters");
  bindRefs(f, false);
  form(f, (v) => {
    filters = Object.fromEntries(Object.entries(v).filter(([, x]) => x !== ""));
    page = 1;
    mapFocus = 0;
    return registry(view);
  });
  if (map) showMap(r);
}
const num = (l, k, v, min = 0) =>
  field(l, k, v, "number", `required min="${min}" step="0.01"`);
function partFields(p, noArea = false) {
  return (
    field(
      "Номер участка",
      "number",
      p.number,
      "text",
      'required placeholder="20-101-001-123" pattern="[0-9]{2}-[0-9]{3}-[0-9]{3}-[0-9]{3,6}"',
    ) +
    (noArea ? "" : num("Площадь, м²", "area", p.area, 0.01)) +
    num("Стоимость, ₸", "cost", p.cost)
  );
}
async function edit(id) {
  const [p, owners] = await Promise.all([
    id ? api("plots/" + id) : {},
    api("owners"),
  ]);
  render(
    "list",
    id ? "Редактирование участка" : "Новый участок",
    `<form class="stack" id="edit"><section class="box stack"><div class="fields">${partFields(p)}${referenceFields(p, true)}${field("Адрес", "address", p.address)}${id ? "<label>Правообладатель<p>" + esc(p.owner_name) + "</p></label>" : sel("Правообладатель", "owner_id", owners)}${sel("Делимость", "divisible", pairs({ true: "Да", false: "Нет" }), String(p.divisible ?? true), true, null)}${sel("Статус", "status", pairs({ draft: "Черновик", registered: "Зарегистрирован" }), p.status || "registered", true, null)}</div><div id="dates">${field("Начало срока", "start_date", p.start_date, "date")}${field("Окончание срока", "end_date", p.end_date, "date")}</div><p id="ha"></p></section><section class="box stack"><h2>Границы</h2>${hint}<div class="map"></div><div class="row">${btn("Отмена", id ? "card:" + id : "back")}${submit()}</div></section></form>`,
    btn("Отмена", id ? "card:" + id : "back"),
  );
  const f = $("#edit"),
    drawn = editMap($(".map"), p.geometry);
  bindRefs(f, true);
  function dates() {
    const temp = D.right_types.find(
      (x) => x.id == f.elements.right_id.value,
    )?.temporary;
    $("#dates").style.display = temp ? "grid" : "none";
    $("#dates").className = "fields";
    $$("#dates input").forEach((x) => (x.disabled = !temp));
  }
  f.elements.right_id.onchange = dates;
  dates();
  const ha = () =>
    ($("#ha").textContent =
      "Площадь: " + fmt(f.elements.area.value / 10000) + " га");
  f.elements.area.oninput = ha;
  ha();
  form(f, async (v) => {
    for (const k of [...Object.keys(refs), "area", "cost"]) v[k] = +v[k];
    v.owner_id = id ? p.owner_id : +v.owner_id;
    v.divisible = v.divisible === "true";
    v.geometry = drawn();
    const r = await api("plots" + (id ? "/" + id : ""), id ? "PUT" : "POST", v);
    notify("Участок сохранён");
    await card(r.id);
  });
}
function details(p) {
  const info = {
    "Кадастровый номер": p.number,
    Статус: statusNames[p.status],
    Регион: p.region,
    Район: p.district,
    "Населённый пункт": p.settlement,
    Адрес: p.address,
    Площадь: fmt(p.area) + " м² · " + fmt(p.hectares) + " га",
    Стоимость: fmt(p.cost) + " ₸",
    Категория: p.category,
    "Целевое назначение": p.purpose,
    "Форма собственности": p.ownership,
    "Вид права": p.right_name,
    Делимость: p.divisible ? "Да" : "Нет",
    Обременение: p.encumbered ? "Да" : "Нет",
    Регистрация: when(p.registered_at),
    Обновление: when(p.updated_at),
  };
  if (p.start_date) info["Срок права"] = p.start_date + " / " + p.end_date;
  if (staff)
    Object.assign(info, {
      Правообладатель: p.owner_name,
      Создание: when(p.created_at),
      "Создал, ID": p.created_by,
      "Изменил, ID": p.updated_by,
    });
  if (p.archived_at)
    Object.assign(info, {
      Причина: p.archive_reason,
      Архивирование: when(p.archived_at),
    });
  return facts(info);
}
let selected;
async function card(id, print = false) {
  const p = (selected = await api("plots/" + id + (print ? "/extract" : ""))),
    live = p.status !== "archived" && !print;
  let tools = btn("К списку", "back");
  if (print)
    tools =
      btn("К карточке", "card:" + id) + btn("Печать / PDF", "print", "primary");
  else {
    tools += btn("На карте", "locate:" + id);
    if (staff)
      tools +=
        btn("История", "history:" + id) +
        btn("Выписка", "extract:" + id) +
        (live ? btn("Редактировать", "edit:" + id, "primary") : "");
  }
  let operations = "",
    related = "";
  if (staff) {
    const transform =
      live && p.status === "registered" && p.divisible
        ? btn("Разделить", "split:" + id)
        : "";
    const arch =
      admin && live
        ? btn("Архивировать", "archiveOne:" + id, "danger")
        : admin && p.archive_kind === "manual"
          ? btn("Восстановить", "restore:" + id)
          : "";
    if (!print)
      operations =
        `<div class="row">${live ? btn("Сменить владельца", "transfer:" + id) : ""}${transform}${arch}</div>` +
        p.operations
          .map(
            (o) =>
              `<div>${o.kind === "split" ? "Разделение" : "Объединение"} №${o.id} · Источники ${o.sources.map((i) => btn("#" + i, "card:" + i, "link")).join(", ")} · Результаты ${o.results.map((i) => btn("#" + i, "card:" + i, "link")).join(", ")}</div>`,
          )
          .join("");
    related = `<section class="box stack"><div class="row"><h2>Обременения</h2>${live ? btn("Добавить обременение", "restrict") : ""}</div>${table(
      [
        "Тип",
        "Описание",
        "Основание",
        "Срок",
        "Статус",
        ...(live ? ["Действие"] : []),
      ],
      p.encumbrances.map((e) => [
        esc(lookup("encumbrance_types", e.type_id)),
        esc(e.description),
        esc(e.basis),
        esc(e.start_date) + " / " + esc(e.end_date || "бессрочно"),
        badge(e.status),
        ...(live
          ? [
              ["active", "scheduled"].includes(e.status)
                ? btn("Снять", "release:" + e.id, "small")
                : "",
            ]
          : []),
      ]),
    )}</section>
 <section class="box stack"><div class="row"><h2>Документы</h2>${live ? btn("Новый документ", "document") : ""}</div>${table(
   [
     "Тип",
     "Номер",
     "Дата",
     "Орган выдачи",
     "Описание",
     ...(live ? ["Действие"] : []),
   ],
   p.documents.map((d) => [
     esc(lookup("document_types", d.type_id)),
     esc(d.number),
     esc(d.issued),
     esc(d.issuer),
     esc(d.description),
     ...(live ? [btn("Изменить", "document:" + d.id, "small")] : []),
   ]),
 )}</section>`;
  }
  render(
    back,
    print ? "Учебная кадастровая выписка" : p.number,
    `<div class="stack">${print ? '<b class="notice">Демонстрационный документ. Не имеет юридической силы. Сформирован ' + when(Date.now()) + "</b>" : ""}<section class="box stack">${details(p)}${operations}</section>${related}</div>`,
    tools,
  );
}
Object.assign(actions, {
  list: () => registry(),
  archive: () => {
    page = 1;
    return registry("archive");
  },
  map: () => registry("map"),
  archiveMap: () => {
    filters.status = "archived";
    return registry("map");
  },
  clear: () => {
    filters = {};
    page = 1;
    mapFocus = 0;
    return registry(current);
  },
  page: (n) => {
    page = +n;
    return registry(current);
  },
  card,
  back: () => registry(back),
  edit,
  extract: (id) => card(id, true),
  print: () => window.print(),
  locate: (id) => {
    filters = { q: selected.number, status: selected.status };
    page = 1;
    mapFocus = +id;
    return registry("map");
  },
  csv: async () => {
    const b = await api("plots/export?" + params(current));
    const a = document.createElement("a");
    a.href = URL.createObjectURL(b);
    a.download = "plots.csv";
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 2000);
  },
});
