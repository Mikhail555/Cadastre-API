"use strict";
const tb = L.drawLocal.draw.toolbar,
  ed = L.drawLocal.edit.toolbar;
tb.actions = { title: "Прервать", text: "Отмена" };
tb.finish = { title: "Замкнуть контур", text: "Завершить" };
tb.undo = { title: "Убрать последнюю точку", text: "Шаг назад" };
tb.buttons.polygon = "Нарисовать границы";
L.drawLocal.draw.handlers.polygon.tooltip = {
  start: "Укажите первую вершину",
  cont: "Добавьте следующую точку",
  end: "Нажмите на первую точку, чтобы замкнуть контур",
};
L.drawLocal.draw.handlers.polyline.error = "Границы не должны пересекаться";
ed.buttons.edit = "Изменить границы";
ed.buttons.editDisabled = "Сначала нарисуйте границы";
ed.actions.save = { title: "Применить", text: "Готово" };
ed.actions.cancel = { title: "Вернуть границы", text: "Отмена" };
L.drawLocal.edit.handlers.edit.tooltip = {
  text: "Перетащите вершину",
  subtext: "Нажмите на вершину для удаления",
};
function baseMap(el) {
  const m = L.map(el, { preferCanvas: false }).setView([48.2, 67.8], 5);
  m.zoomControl.getContainer().querySelector("a").title = "Приблизить";
  m.zoomControl.getContainer().querySelectorAll("a")[1].title = "Отдалить";
  const tiles = L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
    maxZoom: 19,
    attribution:
      '© <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>',
  }).addTo(m);
  tiles.once("tileerror", () => {
    if (el.isConnected && !el.parentElement.querySelector(".tileWarning"))
      el.insertAdjacentHTML(
        "afterend",
        '<small class="tileWarning">Подложка недоступна. Контуры и инструменты работают без неё.</small>',
      );
  });
  return m;
}
function editMap(el, initial = null, refs = []) {
  const m = baseMap(el),
    group = L.featureGroup().addTo(m),
    context = L.featureGroup().addTo(m);
  refs.forEach((g) =>
    L.geoJSON(g, {
      interactive: false,
      style: { color: "#526678", dashArray: "6 5", fillOpacity: 0.08 },
    }).addTo(context),
  );
  if (initial)
    L.geoJSON(initial, { style: { color: "#057765" } }).eachLayer((l) =>
      group.addLayer(l),
    );
  if (initial || refs.length)
    m.fitBounds((initial ? group : context).getBounds(), {
      padding: [32, 32],
      maxZoom: 18,
    });
  else m.setView([43.25, 76.96], 15);
  const draw = new L.Control.Draw({
    draw: {
      polygon: {
        allowIntersection: false,
        showArea: false,
        shapeOptions: { color: "#087865" },
      },
      polyline: false,
      rectangle: false,
      circle: false,
      circlemarker: false,
      marker: false,
    },
    edit: { featureGroup: group, remove: false },
  });
  m.addControl(draw);
  let active = false;
  m.on("draw:drawstart draw:editstart", () => (active = true));
  m.on("draw:drawstop draw:editstop", () => (active = false));
  m.on("draw:created", (e) => {
    group.clearLayers();
    group.addLayer(e.layer);
  });
  return () => {
    if (active)
      throw Error("Завершите рисование или нажмите «Готово» на карте");
    const l = group.getLayers()[0];
    if (!l) throw Error("Нарисуйте границы каждого участка");
    return l.toGeoJSON(9).geometry;
  };
}
function overviewMarkers(m, layers) {
  const labels = L.layerGroup().addTo(m);
  function refresh() {
    labels.clearLayers();
    if (m.getZoom() >= 13) return;
    const groups = [];
    layers.eachLayer((layer) => {
      const pt = m.latLngToLayerPoint(layer.getBounds().getCenter());
      let g = groups.find((v) => v.point.distanceTo(pt) < 44);
      if (!g) {
        g = { point: pt, items: [] };
        groups.push(g);
      }
      g.items.push(layer);
    });
    groups.forEach((g) => {
      const bounds = L.latLngBounds([]);
      g.items.forEach((l) => bounds.extend(l.getBounds()));
      const names = [
        ...new Set(g.items.map((l) => l.feature.properties.settlement)),
      ].join(", ");
      const marker = L.marker(bounds.getCenter(), {
        title: names,
        icon: L.divIcon({
          className: "cluster",
          iconSize: [34, 34],
          html: String(g.items.length),
        }),
      });
      marker
        .bindTooltip(esc(names))
        .on("click", () =>
          m.fitBounds(bounds, { padding: [25, 25], maxZoom: 17 }),
        )
        .addTo(labels);
    });
  }
  m.on("zoomend", refresh);
  refresh();
}
function showMap(data) {
  const m = baseMap($("#map"));
  let chosen = null;
  const layers = L.geoJSON(data, {
    style: (f) => ({
      color: color(f.properties.category_id - 1),
      weight: 2,
      fillOpacity: 0.43,
    }),
    onEachFeature: (f, l) => {
      const p = f.properties;
      l.bindTooltip(esc(p.number));
      l.bindPopup(
        `<strong>${esc(p.number)}</strong><p>${esc(p.settlement)}, ${esc(p.address)}</p><p>${fmt(p.area)} м²</p>${btn("Карточка участка", "card:" + p.id, "link")}`,
      );
      l.on("click", () => {
        if (chosen) layers.resetStyle(chosen);
        chosen = l;
        mapFocus = p.id;
        l.setStyle({ color: "#cf3d32", weight: 4, fillOpacity: 0.6 });
        m.fitBounds(l.getBounds(), { maxZoom: 18, padding: [35, 35] });
        l.openPopup();
      });
    },
  }).addTo(m);
  if (layers.getLayers().length)
    m.fitBounds(layers.getBounds(), { maxZoom: 17, padding: [20, 20] });
  overviewMarkers(m, layers);
  if (mapFocus)
    layers.eachLayer((l) => {
      if (l.feature.properties.id === mapFocus) l.fire("click");
    });
  $("#legend").innerHTML = D.land_categories
    .filter((c) => data.features.some((f) => f.properties.category_id === c.id))
    .map(
      (c) =>
        `<div><i style="background:${color(c.id - 1)}"></i>${esc(c.name)}</div>`,
    )
    .join("");
}
const hint =
  '<p class="muted">Выберите инструмент многоугольника слева. Поставьте не менее трёх точек и нажмите на первую вершину. Для изменения перетащите вершины в режиме редактирования и нажмите «Готово». Новый контур заменит предыдущий.</p>';
async function split(id) {
  const p = await api("plots/" + id);
  let editors = [];
  render(
    "list",
    "Разделение участка",
    `<div class="box stack"><h2>${esc(p.number)} · ${fmt(p.area)} м²</h2><p>Серый контур показывает исходные границы. Для каждой части укажите новую стоимость и нарисуйте отдельный полигон.</p>${hint}${field("Количество частей", "count", 2, "number", 'min="2" max="100" required')}<form class="stack" id="split"><div class="stack" id="parts"></div><b id="sum"></b><div>${submit("Разделить и архивировать исходный участок")}</div></form></div>`,
    btn("Отмена", "card:" + id),
  );
  const f = $("#split"),
    count = $("[name=count]");
  function sum() {
    $("#sum").textContent =
      "Сумма площадей: " +
      fmt($$(".part [name=area]").reduce((a, b) => a + Number(b.value), 0)) +
      " из " +
      fmt(p.area) +
      " м²";
  }
  function update() {
    if (!count.checkValidity()) return;
    const n = Number(count.value);
    while (editors.length > n) {
      editors.pop();
      $("#parts").lastElementChild.remove();
    }
    while (editors.length < n) {
      $("#parts").insertAdjacentHTML(
        "beforeend",
        `<section class="part stack"><h3>Часть ${editors.length + 1}</h3><div class="fields">${partFields({})}</div><div class="map mini"></div></section>`,
      );
      editors.push(
        editMap($("#parts").lastElementChild.querySelector(".map"), null, [
          p.geometry,
        ]),
      );
    }
    sum();
  }
  count.onchange = update;
  f.oninput = sum;
  update();
  form(f, async () => {
    if (!count.checkValidity()) throw Error("Укажите от 2 до 100 частей");
    const parts = $$(".part").map((el, i) => ({
      number: $("[name=number]", el).value,
      area: +$("[name=area]", el).value,
      cost: +$("[name=cost]", el).value,
      geometry: editors[i](),
    }));
    if (
      !confirm("Архивировать исходный участок без возможности восстановления?")
    )
      return;
    const r = await api("plots/" + id + "/split", "POST", { parts });
    notify("Создано участков: " + r.ids.length);
    await card(r.ids[0]);
  });
}
async function merge() {
  const all = await api("plots/geojson?status=registered");
  const items = all.features.map((f) => ({
    ...f.properties,
    geometry: f.geometry,
  }));
  let drawn;
  render(
    "list",
    "Объединение участков",
    `<form id="merge" class="box stack"><p>Выберите участки с одинаковым владельцем, местоположением, категорией, назначением и правом. При смене выбора нужно нарисовать контур заново.</p><div class="scroll" style="max-height:280px">${items.map((p) => `<label class="fact"><input type="checkbox" name="ids" value="${p.id}"> ${esc(p.number)} · ${esc(p.owner_name)} · ${esc(p.settlement)} · ${fmt(p.area)} м² ${p.encumbered ? "(обременён)" : ""}</label>`).join("")}</div><b id="total"></b><div class="fields">${partFields({}, true)}</div>${hint}<div id="merged"></div><div>${submit("Объединить участки")}</div></form>`,
    btn("Отмена", "list"),
  );
  const chosen = () =>
    $$("[name=ids]:checked").map((x) => items.find((p) => p.id === +x.value));
  function update() {
    const a = chosen();
    $("#total").textContent =
      "Выбрано: " +
      a.length +
      " · " +
      fmt(a.reduce((n, p) => n + p.area, 0)) +
      " м²";
    $("#merged").innerHTML = '<div class="map"></div>';
    drawn = editMap(
      $("#merged .map"),
      null,
      a.map((x) => x.geometry),
    );
  }
  $$("[name=ids]").forEach((c) => (c.onchange = update));
  update();
  form($("#merge"), async (v) => {
    const ids = chosen().map((p) => p.id);
    if (ids.length < 2) throw Error("Выберите минимум два участка");
    const result = { number: v.number, cost: +v.cost, geometry: drawn() };
    if (
      !confirm("Архивировать исходные участки без возможности восстановления?")
    )
      return;
    const r = await api("plots/merge", "POST", { ids, result });
    notify("Участки объединены");
    await card(r.ids[0]);
  });
}
Object.assign(actions, { split, merge });
