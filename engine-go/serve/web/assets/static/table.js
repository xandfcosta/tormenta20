//#region serve/web/assets/src/lib/map-drop.ts
var e = "application/x-t20-creature-", t = "application/x-t20-piece";
function n() {
	document.addEventListener("dragstart", (n) => {
		let r = n.target.closest?.("[data-library-piece]");
		if (r?.dataset.libraryPiece && n.dataTransfer) {
			n.dataTransfer.clearData(), n.dataTransfer.setData(t, r.dataset.libraryPiece), n.dataTransfer.effectAllowed = "copy";
			return;
		}
		let i = n.target.closest?.("[data-creature]");
		!i?.dataset.creature || !n.dataTransfer || (n.dataTransfer.clearData(), n.dataTransfer.setData(e + (i.dataset.creatureSide ?? "1"), i.dataset.creature), n.dataTransfer.effectAllowed = "copy");
	});
}
function r(t) {
	if (i(t)) return 1;
	let n = t.dataTransfer?.types.find((t) => t.startsWith(e));
	return n ? Number(n.slice(27)) : null;
}
var i = (e) => e.dataTransfer?.types.includes(t) ?? !1;
function a(e, t) {
	let n = t.getBoundingClientRect(), r = n.width / t.offsetWidth || 1, i = (e) => Number.parseFloat(t.style.getPropertyValue(e)) || 0, [a, o, s] = [
		i("--quadrado"),
		i("--vista-x"),
		i("--vista-y")
	], c = Math.floor(((e.clientX - n.left) / r + o) / a), l = Math.floor(((e.clientY - n.top) / r + s) / a);
	return {
		x: c,
		y: l,
		left: n.left + (c * a - o) * r,
		top: n.top + (l * a - s) * r,
		size: a * r
	};
}
function o(n, o) {
	let s = () => n.hidden = !0;
	document.addEventListener("dragover", (e) => {
		let t = r(e);
		if (t === null) return;
		let s = e.target.closest(".board-scene");
		if (o(s ? i(e) ? "Solte para pôr a peça nesta casa" : "Solte para pôr na fila e nesta casa" : "Leve até o mapa"), n.hidden = s === null, !s) return;
		e.preventDefault(), e.dataTransfer && (e.dataTransfer.dropEffect = "copy");
		let { left: c, top: l, size: u } = a(e, s);
		Object.assign(n.style, {
			left: `${c}px`,
			top: `${l}px`,
			width: `${u * t}px`,
			height: `${u * t}px`
		});
	}), document.addEventListener("drop", (n) => {
		let o = r(n), c = n.target.closest(".board-scene");
		if (s(), o === null || !c) return;
		n.preventDefault();
		let { x: l, y: u } = a(n, c), d = (e, t) => c.dispatchEvent(new CustomEvent(e, {
			bubbles: !0,
			detail: {
				...t,
				square: {
					x: l,
					y: u
				}
			}
		}));
		i(n) ? d("piece-dropped", { piece: JSON.parse(n.dataTransfer?.getData(t) ?? "{}") }) : d("creature-dropped", { creature: n.dataTransfer?.getData(e + o) });
	}), document.addEventListener("dragend", s), document.addEventListener("dragleave", (e) => e.relatedTarget === null && s());
}
//#endregion
//#region serve/web/assets/src/lib/float-card.ts
var s = "t20-float-card", c = "t20-float-fold-once", l = 12;
function u(e) {
	if (!e) return null;
	try {
		let t = JSON.parse(e);
		return typeof t.x != "number" || typeof t.y != "number" || !Number.isFinite(t.x) || !Number.isFinite(t.y) ? null : {
			x: t.x,
			y: t.y
		};
	} catch {
		return null;
	}
}
function d(e, t, n) {
	return {
		x: Math.min(Math.max(0, e.x), Math.max(0, n.width - t.width)),
		y: Math.min(Math.max(0, e.y), Math.max(0, n.height - t.height))
	};
}
function f() {
	return document.querySelector("[data-float]");
}
function p(e) {
	return getComputedStyle(e).position === "fixed";
}
var m = null;
function h(e, t) {
	e.style.setProperty("--float-x", `${t.x}px`), e.style.setProperty("--float-y", `${t.y}px`), m = t;
}
function g(e) {
	return m !== null && e.hasAttribute("data-float") && !e.style.getPropertyValue("--float-y");
}
function ee(e, t) {
	let n = e.getBoundingClientRect(), r = {
		width: window.innerWidth,
		height: window.innerHeight
	}, i = {
		x: r.width - n.width - l,
		y: r.height - n.height - l
	};
	h(e, d(u(t.getItem(s)) ?? i, n, r));
}
function te(e, t) {
	let n = t.getItem(c) !== null;
	e.toggleAttribute("data-folded", n), e.querySelector("[data-float-fold]")?.setAttribute("aria-expanded", n ? "false" : "true");
}
function ne(e, t) {
	te(e, t), m && g(e) && h(e, m);
}
function _(e) {
	let t = f();
	if (!t) {
		e.removeItem(c);
		return;
	}
	te(t, e), p(t) && ee(t, e);
}
function re(e = window.localStorage) {
	let t = null;
	document.addEventListener("pointerdown", (e) => {
		let n = e.target?.closest("[data-float-handle]"), r = n?.closest("[data-float]");
		if (!r || !p(r) || e.target.closest("button, a, input")) return;
		let i = r.getBoundingClientRect();
		t = {
			card: r,
			dx: e.clientX - i.left,
			dy: e.clientY - i.top,
			pointer: e.pointerId
		}, n.setPointerCapture(e.pointerId), r.dataset.dragging = "", e.preventDefault();
	}), document.addEventListener("pointermove", (e) => {
		if (!t || e.pointerId !== t.pointer) return;
		let n = {
			x: e.clientX - t.dx,
			y: e.clientY - t.dy
		};
		h(t.card, d(n, t.card.getBoundingClientRect(), {
			width: window.innerWidth,
			height: window.innerHeight
		}));
	});
	let n = (n) => {
		if (!t || n.pointerId !== t.pointer) return;
		let r = t.card.getBoundingClientRect();
		e.setItem(s, JSON.stringify({
			x: Math.round(r.left),
			y: Math.round(r.top)
		})), delete t.card.dataset.dragging, t = null;
	};
	document.addEventListener("pointerup", n), document.addEventListener("pointercancel", n), document.addEventListener("click", (t) => {
		let n = t.target?.closest("[data-float-fold]")?.closest("[data-float]");
		n && (n.hasAttribute("data-folded") ? e.removeItem(c) : e.setItem(c, "1"), _(e));
	});
	let r = 0, i = () => {
		r ||= requestAnimationFrame(() => {
			r = 0, _(e);
		});
	}, a = new ResizeObserver(i), o = () => {
		let t = f();
		t && (ne(t, e), a.observe(t)), i();
	};
	new MutationObserver(o).observe(document.body, {
		subtree: !0,
		childList: !0
	}), new MutationObserver((e) => {
		e.some((e) => g(e.target)) && o();
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeFilter: ["style"]
	}), window.addEventListener("resize", i), o();
}
//#endregion
//#region serve/web/assets/src/lib/desk-windows.ts
var v = "application/x-t20-module-", y = {
	width: 480,
	height: 760
}, ie = 5e3, b = (e) => e?.querySelector("[data-desk-draft]") ?? null;
function x(e, t) {
	!e || t === null || e.value === t || (e.value = t, e.dispatchEvent(new Event("input", { bubbles: !0 })));
}
function S(e) {
	return e.dataTransfer?.types.find((e) => e.startsWith(v))?.slice(25) ?? null;
}
var ae = class {
	away = /* @__PURE__ */ new Set();
	channel = new BroadcastChannel(`t20:desk:${window.location.pathname}`);
	typedAt = /* @__PURE__ */ new Map();
	constructor(e) {
		this.around = e;
	}
	listen() {
		this.channel.addEventListener("message", (e) => this.hear(e.data)), document.addEventListener("input", (e) => {
			let t = e.target, n = t.matches("[data-desk-draft]") && t.closest("[data-module]")?.dataset.module;
			n && this.typedAt.set(n, Date.now());
		}), window.addEventListener("pagehide", () => this.farewell());
	}
	rollCall() {
		this.tell({ say: "who" });
	}
	farewell() {
		this.tell({ say: "bye" });
	}
	isAway(e) {
		return this.away.has(e);
	}
	send(e, t) {
		let n = this.around.boxOf(e), r = t ? `,left=${Math.round(t.screenX)},top=${Math.round(t.screenY)}` : "";
		return window.open(n?.dataset.modulePage, n?.dataset.moduleWindow, `popup,width=${y.width},height=${y.height}${r}`) !== null;
	}
	bringForward(e) {
		let t = window.open("", this.around.boxOf(e)?.dataset.moduleWindow);
		return t ? t.location.href === "about:blank" ? (t.close(), !1) : (t.focus(), !0) : !1;
	}
	close(e) {
		this.away.has(e) && this.tell({
			say: "close",
			id: e
		});
	}
	tell(e) {
		this.channel.postMessage(e);
	}
	hear(e) {
		if (e.say === "here") {
			if (this.tell({ say: "welcome" }), this.away.has(e.id)) return;
			this.away.add(e.id);
			let t = b(this.around.boxOf(e.id));
			t && Date.now() - (this.typedAt.get(e.id) ?? 0) < ie && this.tell({
				say: "draft",
				id: e.id,
				draft: t.value
			}), this.around.arrived(e.id);
		}
		e.say === "gone" && (this.away.delete(e.id), x(b(this.around.boxOf(e.id)), e.draft), this.around.left(e.id)), e.say === "back" && this.around.comesBack(e.id);
	}
};
function oe() {
	let e = document.querySelector("[data-apart]"), t = e?.dataset.apart;
	if (!e || !t) return;
	let n = new BroadcastChannel(`t20:desk:${window.location.pathname.replace(/\/[^/]+$/, "")}`), r = (e) => n.postMessage(e), i = (t) => {
		e.draggable = t, e.toggleAttribute("data-desk-open", t);
	};
	n.addEventListener("message", ({ data: e }) => {
		e.say === "who" && r({
			say: "here",
			id: t
		}), e.say === "welcome" && i(!0), e.say === "bye" && i(!1), e.say === "draft" && e.id === t && x(b(document), e.draft), e.say === "close" && e.id === t && window.close();
	}), window.addEventListener("load", () => r({
		say: "here",
		id: t
	})), window.addEventListener("pagehide", () => r({
		say: "gone",
		id: t,
		draft: b(document)?.value ?? null
	})), e.querySelector("[data-apart-back]")?.addEventListener("click", () => {
		r({
			say: "back",
			id: t
		}), window.close();
	}), e.addEventListener("dragstart", (e) => {
		e.dataTransfer?.setData(v + t, t), e.dataTransfer && (e.dataTransfer.effectAllowed = "move");
	});
}
//#endregion
//#region serve/web/assets/src/lib/desk-layout.ts
var C = [
	"left",
	"top",
	"bottom",
	"right"
], w = {
	w: 5,
	h: 4
}, T = 8, se = 60, E = {
	min: .25,
	max: 1.5
};
function D(e, t) {
	return e.x < t.x + t.w && t.x < e.x + e.w && e.y < t.y + t.h && t.y < e.y + e.h;
}
function O(e, t) {
	let n = (n, r) => !t.some((t) => D({
		...e,
		x: n,
		y: r
	}, t));
	if (n(e.x, e.y)) return {
		x: e.x,
		y: e.y
	};
	for (let t = 1; t < se; t++) {
		let r = ce(e, t).filter((e) => n(e.x, e.y));
		if (r.length > 0) {
			let { x: e, y: t } = r.reduce((e, t) => t.far < e.far ? t : e);
			return {
				x: e,
				y: t
			};
		}
	}
	return {
		x: e.x,
		y: Math.max(...t.map((e) => e.y + e.h))
	};
}
function ce(e, t) {
	let n = [];
	for (let r = -t; r <= t; r++) for (let i = -t; i <= t; i++) Math.max(Math.abs(r), Math.abs(i)) === t && n.push({
		x: e.x + r,
		y: e.y + i,
		far: Math.hypot(r, i)
	});
	return n;
}
function k(e, t, n) {
	let r = e.map((e) => ({ ...e })), i = r.find((e) => e.id === t);
	if (!i) return r;
	let a = { ...i };
	return i.w = Math.max(w.w, n.w), i.h = Math.max(w.h, n.h), A(r, i, a, i), r;
}
function A(e, t, n, r) {
	for (let i of e) {
		if (i === t || i === r || !D(t, i)) continue;
		let a = { ...i };
		n.x + n.w <= i.x ? i.x = t.x + t.w : i.y = t.y + t.h, A(e, i, a, r);
	}
}
function j(e) {
	let t = Math.min(...e.map((e) => e.x)), n = Math.min(...e.map((e) => e.y));
	return {
		x: t,
		y: n,
		w: Math.max(...e.map((e) => e.x + e.w)) - t,
		h: Math.max(...e.map((e) => e.y + e.h)) - n
	};
}
function le(e, t) {
	let n = (e) => (e - 8) / 44, r = Math.max(w.h, n(e.height)), i = t.includes("queue") ? T : 0;
	return [{
		id: "queue",
		x: 0,
		y: 0,
		w: T,
		h: r
	}, {
		id: "board",
		x: i,
		y: 0,
		w: Math.max(w.w, n(e.width) - i),
		h: r
	}].filter((e) => t.includes(e.id));
}
function M(e, t, n, r) {
	let i = (n) => e[n].filter((e) => e !== t);
	return {
		left: i("left"),
		top: i("top"),
		bottom: i("bottom"),
		right: i("right"),
		[n]: i(n).toSpliced(r, 0, t)
	};
}
function N(e, t) {
	let [n, r] = [e.w * 44 + 8, e.h * 44 + 8], i = P(Math.min(1, t.width / n, t.height / r));
	return {
		z: i,
		x: (t.width - n * i) / 2 - e.x * 44 * i,
		y: (t.height - r * i) / 2 - e.y * 44 * i
	};
}
function ue(e, t, n) {
	let r = P(t), i = r / e.z;
	return {
		z: r,
		x: n.x - (n.x - e.x) * i,
		y: n.y - (n.y - e.y) * i
	};
}
function P(e) {
	return Math.max(E.min, Math.min(E.max, e));
}
function F(e, t) {
	let n = 44 * e.z;
	return {
		x: -e.x / n,
		y: -e.y / n,
		w: t.width / n,
		h: t.height / n
	};
}
function de(e, t, n) {
	let r = e.filter((e) => e.id !== t.id), i = { ...t };
	for (; r.some((e) => D(i, e));) i.x += n.x, i.y += n.y;
	return e.map((e) => e.id === t.id ? i : e);
}
function fe(e, t, n) {
	let r = e.filter((e) => !t.some((t) => t.id === e.id)), i = j(t), a = O({
		id: "",
		w: i.w,
		h: i.h,
		x: Math.round(n.x - i.w / 2),
		y: Math.round(n.y - i.h / 2)
	}, r);
	return [...r, ...t.map((e) => ({
		...e,
		x: e.x + a.x - i.x,
		y: e.y + a.y - i.y
	}))];
}
function I(e, t) {
	try {
		let n = JSON.parse(e ?? "null");
		if (!n) return null;
		let r = n.camera ?? {
			x: 0,
			y: 0,
			z: 1
		}, i = C.flatMap((e) => t[e]), a = n.modules.filter((e) => i.includes(e.id));
		if (!a.flatMap((e) => [
			e.x,
			e.y,
			e.w,
			e.h
		]).concat(r.x, r.y, r.z).every(Number.isFinite) || r.z <= 0) return null;
		let o = t;
		for (let e of C) for (let t of n.docks?.[e] ?? []) i.includes(t) && (o = M(o, t, e, i.length));
		return {
			modules: a,
			camera: r,
			docks: o,
			arranged: n.arranged ?? !0
		};
	} catch {
		return null;
	}
}
//#endregion
//#region serve/web/assets/src/lib/desk-camera.ts
var pe = 260, L = 1200, me = 40;
function R(e, t) {
	let n = (r) => {
		window.removeEventListener("pointermove", e), window.removeEventListener("pointerup", n), window.removeEventListener("pointercancel", n), t(r);
	};
	window.addEventListener("pointermove", e), window.addEventListener("pointerup", n), window.addEventListener("pointercancel", n);
}
var he = class {
	at = {
		x: 0,
		y: 0,
		z: 1
	};
	flight = 0;
	destination = null;
	ownerTimer = 0;
	minimapTimer = 0;
	constructor(e, t, n) {
		this.desk = e, this.world = t, this.around = n;
	}
	get view() {
		return {
			width: this.desk.clientWidth,
			height: this.desk.clientHeight
		};
	}
	get resting() {
		return this.destination ?? this.at;
	}
	told = 0;
	draw() {
		let { x: e, y: t, z: n } = this.at;
		this.world.style.transform = `translate(${Math.round(e)}px, ${Math.round(t)}px) scale(${n})`, this.desk.style.setProperty("--desk-cell", `${44 * n}px`), this.desk.style.setProperty("--desk-x", `${e + 8 / 2 * n}px`), this.desk.style.setProperty("--desk-y", `${t + 8 / 2 * n}px`);
		let r = this.desk.querySelector("[data-desk-do=\"reset\"]");
		r && (r.textContent = `${Math.round(n * 100)}%`, r.setAttribute("aria-label", `Zoom da mesa: ${Math.round(n * 100)}%. Voltar a 100%`)), this.drawMinimap(), n !== this.told && (this.told = n, this.world.dispatchEvent(new CustomEvent("desk-zoomed", { bubbles: !0 })));
	}
	drawMinimap() {
		let e = this.desk.querySelector("[data-desk-mini]");
		if (!e) return;
		let t = F(this.at, this.view), n = this.around.modules(), r = j([...n, t]);
		e.setAttribute("viewBox", `${r.x - 1} ${r.y - 1} ${r.w + 2} ${r.h + 2}`), e.replaceChildren(...[...n.map((e) => ({
			...e,
			kind: e.id
		})), {
			...t,
			kind: "view"
		}].map((e) => {
			let t = document.createElementNS("http://www.w3.org/2000/svg", "rect");
			for (let [n, r] of Object.entries({
				x: e.x,
				y: e.y,
				width: e.w,
				height: e.h
			})) t.setAttribute(n, String(r));
			return t.setAttribute("data-kind", e.kind), t;
		}));
	}
	look(e) {
		this.at = e, this.draw(), this.openMinimap(), this.around.moved();
	}
	pan(e, t) {
		this.land(), this.nameOwner("desk"), this.look({
			...this.at,
			x: this.at.x + e,
			y: this.at.y + t
		});
	}
	zoom(e) {
		this.zoomTo(this.at.z * e);
	}
	zoomBack() {
		this.zoomTo(1);
	}
	zoomTo(e, t = {
		x: this.view.width / 2,
		y: this.view.height / 2
	}) {
		this.land(), this.look(ue(this.at, e, t));
	}
	land() {
		this.flight++, this.destination = null;
	}
	flyTo(e) {
		let t = ++this.flight, n = this.at, r = performance.now();
		if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
			this.look(e);
			return;
		}
		this.destination = e;
		let i = (a) => {
			if (t !== this.flight) return;
			let o = Math.min(1, Math.max(0, (a - r) / pe)), s = 1 - (1 - o) ** 3, c = (e, t) => e + (t - e) * s;
			this.look({
				x: c(n.x, e.x),
				y: c(n.y, e.y),
				z: c(n.z, e.z)
			}), o < 1 ? requestAnimationFrame(i) : this.destination = null;
		};
		requestAnimationFrame(i);
	}
	openMinimap() {
		this.desk.setAttribute("data-stirred", ""), window.clearTimeout(this.minimapTimer), this.minimapTimer = window.setTimeout(() => this.desk.removeAttribute("data-stirred"), L);
	}
	nameOwner(e) {
		this.hint(e === "desk" ? "Mexendo na mesa" : "Mexendo no mapa", e);
	}
	hint(e, t = "desk") {
		this.desk.setAttribute("data-owner", t);
		let n = this.desk.querySelector("[data-desk-hud]");
		n && (n.textContent = e), window.clearTimeout(this.ownerTimer), this.ownerTimer = window.setTimeout(() => this.desk.removeAttribute("data-owner"), L);
	}
	bringHeadIn(e) {
		let { x: t, y: n, z: r } = this.at, [i, a] = [(e.x * 44 + 8) * r + t, (e.y * 44 + 8) * r + n], o = Math.min((e.w * 44 - 8) * r, this.view.width - 16), s = (e, t, n) => Math.max(0, 8 - e) + Math.min(0, n - 8 - (e + t)), [c, l] = [s(i, o, this.view.width), s(a, me * r, this.view.height)];
		(c || l) && this.flyTo({
			x: t + c,
			y: n + l,
			z: r
		});
	}
	zoomAt(e, t) {
		this.nameOwner("desk"), this.zoomTo(this.at.z * t, this.within(e));
	}
	within(e) {
		let t = this.desk.getBoundingClientRect();
		return {
			x: e.clientX - t.left,
			y: e.clientY - t.top
		};
	}
	onDesk(e) {
		let t = this.within(e);
		return {
			x: (t.x - this.at.x) / this.at.z,
			y: (t.y - this.at.y) / this.at.z
		};
	}
	followMinimap(e, t) {
		e.preventDefault();
		let n = t.getScreenCTM()?.inverse();
		if (!n) return;
		let r = (e) => {
			let t = new DOMPoint(e.clientX, e.clientY).matrixTransform(n);
			this.land();
			let r = 44 * this.at.z;
			this.look({
				...this.at,
				x: this.view.width / 2 - t.x * r,
				y: this.view.height / 2 - t.y * r
			});
		};
		r(e), R(r, () => {});
	}
}, z = 8, ge = class {
	constructor(e) {
		this.drawer = e;
	}
	dock(e) {
		return document.querySelector(`[data-dock="${e}"]`);
	}
	item(e) {
		return document.querySelector(`[data-dock-item="${e}"]`);
	}
	sideOf(e) {
		return C.find((t) => this.item(e)?.closest(`[data-dock="${t}"]`));
	}
	read() {
		let e = (e) => [...this.dock(e)?.querySelectorAll("[data-dock-item]") ?? []].map((e) => e.dataset.dockItem ?? "");
		return {
			left: e("left"),
			top: e("top"),
			bottom: e("bottom"),
			right: e("right")
		};
	}
	seat(e, t, n, r) {
		for (let i of C) {
			let a = this.dock(i);
			a && e[i].forEach((e, i) => {
				let o = this.item(e);
				o && (a.children[i] !== o && a.insertBefore(o, a.children[i] ?? null), o.hidden = t.has(e) && !o.querySelector("[aria-controls]"), o.toggleAttribute("data-away", r(e)), o.querySelector("[data-desk-do=\"open\"]")?.setAttribute("aria-expanded", n === e ? "true" : "false"));
			});
		}
		for (let n of document.querySelectorAll("#gm-modules [data-desk-module]")) {
			let r = n.dataset.deskModule ?? "", i = n.dataset.deskDo === "place" ? t.has(r) : !t.has(r) && e[n.dataset.dockTo].includes(r);
			n.setAttribute("aria-pressed", i ? "true" : "false");
		}
	}
	seatInbox(e) {
		let t = document.getElementById("gm-inbox"), n = e ? e.querySelector("[data-desk-body]") : document.querySelector(".ds-gm-foot");
		if (!t || !n) return;
		let r = this.item("inbox")?.getBoundingClientRect();
		t.dataset.side = this.sideOf("inbox"), r && (t.style.setProperty("--bell-left", `${r.left}px`), t.style.setProperty("--bell-top", `${r.top}px`)), t.parentElement !== n && (n.append(t), t.toggleAttribute("data-placed", e !== null));
	}
	anchorDrawer(e, t) {
		let n = this.sideOf(e) ?? "right", [r, i] = [this.item(e)?.getBoundingClientRect(), this.drawer.parentElement?.getBoundingClientRect()];
		this.drawer.dataset.side = n, this.drawer.style.setProperty("--drawer-width", `${t.width}px`), this.drawer.style.setProperty("--drawer-height", `${t.height}px`), r && i && this.drawer.style.setProperty("--drawer-left", `${Math.max(0, Math.min(r.left - i.left, i.width - t.width))}px`);
	}
	offer(e) {
		document.body.setAttribute("data-docking", "");
		let t = this.sideAt(e);
		return this.light(t), t;
	}
	withdraw() {
		document.body.removeAttribute("data-docking"), this.light(null);
	}
	light(e) {
		for (let t of C) this.dock(t)?.toggleAttribute("data-hot", t === e);
	}
	sideAt(e) {
		return C.find((t) => {
			let n = this.dock(t)?.getBoundingClientRect();
			return n && n.width > 0 && e.clientX >= n.left - z && e.clientX <= n.right + z && e.clientY >= n.top - z && e.clientY <= n.bottom + z;
		}) ?? null;
	}
	indexAt(e, t, n) {
		let r = e === "top" || e === "bottom", i = [...this.dock(e)?.querySelectorAll("[data-dock-item]") ?? []].filter((e) => e.dataset.dockItem !== t), a = i.findIndex((e) => {
			let t = e.getBoundingClientRect();
			return t.width > 0 && (r ? n.clientX < t.left + t.width / 2 : n.clientY < t.top + t.height / 2);
		});
		return a < 0 ? i.length : a;
	}
}, B = 5, _e = 220, V = 6;
function ve() {
	return document.activeElement?.closest("input, textarea, select, [contenteditable]") != null;
}
function ye({ clientX: e, clientY: t }) {
	return e < -V || t < -V || e > window.innerWidth + V || t > window.innerHeight + V;
}
var be = class {
	wheelTimer = 0;
	wheelOwner = null;
	constructor(e, t, n) {
		this.desk = e, this.world = t, this.gmDesk = n;
	}
	listen() {
		this.desk.addEventListener("wheel", (e) => this.onWheel(e), {
			passive: !1,
			capture: !0
		}), this.desk.addEventListener("pointerdown", (e) => this.onPointerDown(e), !0), this.desk.addEventListener("auxclick", (e) => e.button === 1 && e.preventDefault()), document.addEventListener("pointerdown", (e) => this.onDockPointerDown(e)), document.addEventListener("dragover", (e) => this.onDragFromWindow(e)), document.addEventListener("drop", (e) => this.onDropFromWindow(e)), document.addEventListener("dragleave", (e) => e.relatedTarget === null && this.forgetLanding()), window.addEventListener("keydown", (e) => this.onKeyDown(e), !0), window.addEventListener("keyup", (e) => e.code === "Space" && this.releaseHand()), window.addEventListener("blur", () => this.releaseHand());
	}
	ownerOf(e) {
		let t = e.target;
		if (this.desk.hasAttribute("data-hand") || this.world.querySelector("[data-moving]")) return "desk";
		if (t.closest(".board-scene")) return "map";
		if (e.ctrlKey || e.metaKey) return "desk";
		for (let e = t; e && e !== this.desk; e = e.parentElement) if (e.scrollHeight > e.clientHeight + 1 && /auto|scroll/.test(getComputedStyle(e).overflowY)) return "module";
		return "desk";
	}
	onWheel(e) {
		if (!this.gmDesk.wide.matches || e.target.closest("dialog, [popover]") || (this.wheelOwner ??= this.ownerOf(e), window.clearTimeout(this.wheelTimer), this.wheelTimer = window.setTimeout(() => this.wheelOwner = null, _e), this.wheelOwner === "module")) return;
		if (e.preventDefault(), this.wheelOwner === "map") {
			e.target.closest(".board-scene") && this.gmDesk.camera.nameOwner("map");
			return;
		}
		e.stopPropagation();
		let t = e.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : 1;
		e.ctrlKey || e.metaKey ? this.gmDesk.camera.zoomAt(e, Math.exp(-Math.max(-60, Math.min(60, e.deltaY * t)) / 300)) : this.gmDesk.camera.pan(-e.deltaX * t, -e.deltaY * t);
	}
	onPointerDown(e) {
		let t = e.target;
		if (!this.gmDesk.wide.matches || t.closest("dialog, [popover]")) return;
		let n = e.button === 0 && (t === this.desk || t === this.world);
		if (e.button === 1 || n || e.button === 0 && this.desk.hasAttribute("data-hand")) {
			this.grabDesk(e);
			return;
		}
		if (e.button !== 0) return;
		let r = t.closest("[data-desk-mini]");
		if (r) {
			this.gmDesk.camera.followMinimap(e, r);
			return;
		}
		let i = t.closest("[data-module]")?.getAttribute("data-module");
		if (i) {
			if (i === this.gmDesk.opened) {
				t.closest(".ds-desk-head") && !t.closest("button:not([data-desk-grip])") && this.pullFromDock(e, i);
				return;
			}
			t.closest("[data-desk-size]") ? this.grabModule(e, i, !0) : t.closest(".ds-desk-head") && !t.closest("button:not([data-desk-grip])") && this.grabModule(e, i, !1);
		}
	}
	grabDesk(e) {
		e.preventDefault(), e.stopPropagation(), this.desk.setAttribute("data-panning", "");
		let t = {
			x: e.clientX,
			y: e.clientY
		};
		R((e) => {
			this.gmDesk.camera.pan(e.clientX - t.x, e.clientY - t.y), t = {
				x: e.clientX,
				y: e.clientY
			};
		}, () => this.desk.removeAttribute("data-panning"));
	}
	grabModule(e, t, n) {
		let [r, i] = [this.gmDesk.find(t), this.gmDesk.boxOf(t)], a = this.world.querySelector("[data-desk-ghost]");
		if (!r || !i || !a) return;
		e.preventDefault();
		let o = this.gmDesk.camera.onDesk(e), s = null;
		R((c) => {
			if (!s && Math.hypot(c.clientX - e.clientX, c.clientY - e.clientY) < B) return;
			let l = this.gmDesk.camera.onDesk(c), [u, d] = [(l.x - o.x) / 44, (l.y - o.y) / 44];
			i.setAttribute("data-moving", ""), this.gmDesk.glide(), n || (this.gmDesk.edges.offer(c), this.offerWindow(c, t)), a.hidden = !1;
			let f = n ? {
				...r,
				w: Math.max(3, r.w + u),
				h: Math.max(3, r.h + d)
			} : {
				...r,
				x: r.x + u,
				y: r.y + d
			};
			s = n ? k(this.gmDesk.modules, t, {
				w: Math.round(f.w),
				h: Math.round(f.h)
			}) : this.movedTo(f);
			for (let e of s) {
				let n = e.id === t ? a : this.gmDesk.boxOf(e.id);
				n && this.gmDesk.put(n, e);
			}
			this.gmDesk.put(i, f);
		}, (e) => {
			i.removeAttribute("data-moving"), a.hidden = !0;
			let r = s && !n && e.type !== "pointercancel" ? this.gmDesk.edges.sideAt(e) : null;
			if (this.gmDesk.edges.withdraw(), s && !n && this.leavesWindow(e, t)) {
				this.gmDesk.draw(), this.gmDesk.sendAway(t, e);
				return;
			}
			if (r) {
				this.gmDesk.dropOn(r, t, e);
				return;
			}
			if (!s || e.type === "pointercancel") {
				this.gmDesk.draw();
				return;
			}
			this.gmDesk.rearrange(s, `${this.gmDesk.subjectOf(t)} mudou de ${n ? "tamanho" : "lugar"}`);
			let o = this.gmDesk.find(t);
			o && this.gmDesk.camera.bringHeadIn(o);
		});
	}
	onDockPointerDown(e) {
		let t = e.target.closest("[data-dock-item]")?.dataset.dockItem;
		t && e.button === 0 && this.gmDesk.wide.matches && this.pullFromDock(e, t);
	}
	pullFromDock(e, t) {
		let n = null;
		R((r) => {
			!n && Math.hypot(r.clientX - e.clientX, r.clientY - e.clientY) < B || (n = this.showLanding(r, t), this.offerWindow(r, t));
		}, (e) => {
			if (this.forgetLanding(), !n) return;
			let r = (e) => e.stopImmediatePropagation();
			window.addEventListener("click", r, {
				capture: !0,
				once: !0
			}), window.setTimeout(() => window.removeEventListener("click", r, !0)), e.type !== "pointercancel" && (this.leavesWindow(e, t) ? this.gmDesk.sendAway(t, e) : this.land(e, t, n));
		});
	}
	showLanding(e, t) {
		let { width: n, height: r } = this.gmDesk.sizeOf(t), i = this.gmDesk.edges.offer(e), a = this.gmDesk.camera.onDesk(e), o = {
			id: t,
			w: n / 44,
			h: r / 44,
			x: Math.round(a.x / 44 - 1),
			y: Math.round(a.y / 44)
		}, s = O(o, this.gmDesk.modules), c = this.world.querySelector("[data-desk-ghost]");
		return c && (c.hidden = i !== null, this.gmDesk.put(c, {
			...o,
			...s
		})), {
			side: i,
			spot: s
		};
	}
	forgetLanding() {
		this.gmDesk.edges.withdraw(), this.world.querySelector("[data-desk-ghost]")?.setAttribute("hidden", "");
	}
	land(e, t, { side: n, spot: r }) {
		n ? this.gmDesk.dropOn(n, t, e) : this.gmDesk.place(t, r);
	}
	leavesWindow(e, t) {
		return e.type !== "pointercancel" && ye(e) && this.gmDesk.hasWindow(t);
	}
	offerWindow(e, t) {
		this.leavesWindow(e, t) && this.gmDesk.camera.hint("Solte para abrir em outra janela");
	}
	onDragFromWindow(e) {
		let t = S(e);
		!t || !this.gmDesk.wide.matches || (e.preventDefault(), this.showLanding(e, t));
	}
	onDropFromWindow(e) {
		let t = S(e);
		if (!t || !this.gmDesk.wide.matches) return;
		e.preventDefault();
		let n = this.showLanding(e, t);
		this.forgetLanding(), this.land(e, t, n), this.gmDesk.windows.close(t);
	}
	movedTo(e) {
		let t = this.gmDesk.modules.filter((t) => t.id !== e.id), n = O({
			...e,
			x: Math.round(e.x),
			y: Math.round(e.y)
		}, t);
		return this.gmDesk.modules.map((t) => t.id === e.id ? {
			...t,
			...n
		} : t);
	}
	onKeyDown(e) {
		if (!this.gmDesk.wide.matches || ve() || document.querySelector("dialog[open], :popover-open")) return;
		if (e.key.toLowerCase() === "z" && (e.ctrlKey || e.metaKey) && !e.shiftKey) {
			if (!this.gmDesk.canUndo) return;
			e.preventDefault(), this.gmDesk.undo();
			return;
		}
		if (e.key === "Escape" && this.gmDesk.opened) {
			if (this.desk.querySelector("[role=\"dialog\"][data-expanded]")) return;
			this.gmDesk.open(null);
			return;
		}
		let t = document.activeElement?.closest("[data-desk-grip]");
		if (t) {
			this.moveByKey(e, t.closest("[data-module]")?.getAttribute("data-module") ?? "");
			return;
		}
		e.code !== "Space" || document.activeElement?.matches(":focus-visible:not(body, main)") || (e.preventDefault(), this.desk.setAttribute("data-hand", ""));
	}
	releaseHand() {
		this.desk.removeAttribute("data-hand");
	}
	moveByKey(e, t) {
		let [n, r] = [{
			ArrowLeft: {
				x: -1,
				y: 0
			},
			ArrowRight: {
				x: 1,
				y: 0
			},
			ArrowUp: {
				x: 0,
				y: -1
			},
			ArrowDown: {
				x: 0,
				y: 1
			}
		}[e.key], this.gmDesk.find(t)];
		if (!n || !r) return;
		if (e.preventDefault(), e.stopPropagation(), e.shiftKey) {
			this.gmDesk.rearrange(k(this.gmDesk.modules, t, {
				w: r.w + n.x,
				h: r.h + n.y
			}), `${this.gmDesk.subjectOf(t)} mudou de tamanho`);
			return;
		}
		let i = {
			...r,
			x: r.x + n.x,
			y: r.y + n.y
		};
		this.gmDesk.rearrange(de(this.gmDesk.modules, i, n), `${this.gmDesk.subjectOf(t)} mudou de lugar`), this.gmDesk.camera.bringHeadIn(this.gmDesk.find(t) ?? i);
	}
};
//#endregion
//#region serve/web/assets/src/lib/desk-presets.ts
function xe(e) {
	let t = document.getElementById("gm-presets"), n = t?.querySelector("[data-preset-form]");
	if (!t || !n) return;
	let r = (n, r) => !n?.dataset.preset || !e.wide.matches ? !1 : (t.matches(":popover-open") && t.hidePopover(), e.takePreset(n.dataset.preset, n.dataset.presetName ?? "", r), !0);
	t.addEventListener("click", (e) => {
		let t = e.target.closest("[data-preset-do]");
		t && r(t.closest("[data-preset]"), t.dataset.presetDo === "add");
	}), document.addEventListener("keydown", (e) => {
		let n = e.altKey && !e.ctrlKey && !e.metaKey ? /^Digit([1-9])$/.exec(e.code) : null;
		n && r(t.querySelectorAll("[data-preset]")[Number(n[1]) - 1] ?? null, !1) && e.preventDefault();
	}), n.addEventListener("submit", (t) => {
		t.preventDefault();
		let { modules: r, docks: i } = e.arrangement;
		n.dispatchEvent(new CustomEvent("preset-kept", { detail: {
			modules: r,
			docks: i
		} }));
	});
}
//#endregion
//#region serve/web/assets/src/lib/gm-desk.ts
var H = "t20:gm-desk", Se = "(min-width: 64rem)", Ce = 220, we = 260, Te = 6e3, Ee = 40;
function De(e = window.localStorage) {
	let t = document.querySelector("[data-desk]"), n = t?.querySelector("[data-desk-world]"), r = t?.querySelector("[data-desk-drawer]");
	t && n && r && new Oe(t, n, r, e).start();
}
var Oe = class {
	modules = [];
	docks;
	opened = null;
	past = [];
	arranged = !1;
	saveTimer = 0;
	glideTimer = 0;
	undoTimer = 0;
	camera;
	edges;
	windows;
	spots = /* @__PURE__ */ new Map();
	wide = window.matchMedia(Se);
	constructor(e, t, n, r) {
		this.desk = e, this.world = t, this.drawer = n, this.storage = r, this.camera = new he(e, t, {
			modules: () => this.modules,
			moved: () => this.saveSoon()
		}), this.edges = new ge(n), this.docks = this.edges.read(), this.windows = new ae({
			boxOf: (e) => this.boxOf(e),
			arrived: (e) => this.leaveFor(e),
			left: () => this.draw(),
			comesBack: (e) => this.place(e, this.spots.get(e))
		});
	}
	start() {
		let e = I(this.storage.getItem(H), this.docks), t = [...this.world.querySelectorAll("[data-module-on-desk]")].map((e) => ({
			id: e.dataset.module ?? "",
			x: 0,
			y: 0,
			w: 1,
			h: 1
		}));
		this.look(e ?? {
			modules: t,
			camera: this.camera.at,
			docks: this.docks,
			arranged: !1
		}), this.camera.at = e?.camera ?? this.camera.at, new ResizeObserver(() => this.fitToView()).observe(this.desk), this.wide.addEventListener("change", () => {
			this.fitToView(), this.greetWindows();
		}), new be(this.desk, this.world, this).listen(), document.addEventListener("click", (e) => this.onClick(e), !0), window.addEventListener("pagehide", () => this.saveTimer && this.save()), this.windows.listen(), xe(this);
		let n = document.querySelector("[data-creature-mark]");
		n && o(n, (e) => this.camera.hint(e)), this.fitToView(), this.greetWindows();
	}
	greetWindows() {
		this.wide.matches ? this.windows.rollCall() : this.windows.farewell();
	}
	look(e) {
		this.modules = e.modules, this.docks = e.docks, this.arranged = e.arranged;
	}
	get arrangement() {
		return {
			modules: this.modules,
			camera: this.camera.resting,
			docks: this.docks,
			arranged: this.arranged
		};
	}
	fitToView() {
		this.wide.matches && !this.arranged && this.camera.view.height > 0 && (this.modules = le(this.camera.view, this.modules.map((e) => e.id))), this.draw();
	}
	boxOf(e) {
		return this.desk.querySelector(`[data-module="${e}"]`);
	}
	find(e) {
		return this.modules.find((t) => t.id === e);
	}
	draw() {
		if (this.wide.matches || (this.opened = null), this.edges.seat(this.docks, new Set(this.modules.map((e) => e.id)), this.opened, (e) => this.windows.isAway(e)), this.seatModules(), this.edges.seatInbox(this.wide.matches && (this.find("inbox") || this.opened === "inbox") ? this.boxOf("inbox") : null), !(!this.wide.matches || this.camera.view.height === 0)) {
			this.desk.setAttribute("data-desk-ready", "");
			for (let e of this.modules) {
				let t = this.boxOf(e.id);
				t && !t.hasAttribute("data-moving") && this.put(t, e);
			}
			this.camera.draw();
		}
	}
	seatModules() {
		for (let e of this.desk.querySelectorAll("[data-module]")) {
			let t = e.dataset.module ?? "", n = t === this.opened ? this.drawer : this.world;
			e.parentElement !== n && n.append(e), e.toggleAttribute("data-placed", this.find(t) !== void 0);
		}
		this.opened && this.edges.anchorDrawer(this.opened, this.sizeOf(this.opened));
	}
	sizeOf(e) {
		let t = this.boxOf(e);
		return {
			width: Number(t?.dataset.moduleWidth) * 44,
			height: Number(t?.dataset.moduleHeight) * 44
		};
	}
	put(e, t) {
		let n = {
			left: t.x * 44 + 8,
			top: t.y * 44 + 8,
			width: t.w * 44 - 8,
			height: t.h * 44 - 8
		};
		for (let [t, r] of Object.entries(n)) e.style.setProperty(`--module-${t}`, `${r}px`);
	}
	saveSoon() {
		this.arranged && (window.clearTimeout(this.saveTimer), this.saveTimer = window.setTimeout(() => this.save(), Ce));
	}
	save() {
		window.clearTimeout(this.saveTimer), this.saveTimer = 0, this.storage.setItem(H, JSON.stringify(this.arrangement));
	}
	rearrange(e, t) {
		this.change({
			modules: e,
			arranged: !0
		}, t);
	}
	change(e, t) {
		this.past = [...this.past, this.arrangement].slice(-Ee), this.look({
			...this.arrangement,
			...e
		}), this.glide(), this.fitToView(), this.save(), this.callBack(), this.offerUndo(t);
	}
	glide() {
		this.world.setAttribute("data-gliding", ""), window.clearTimeout(this.glideTimer), this.glideTimer = window.setTimeout(() => this.world.removeAttribute("data-gliding"), we);
	}
	offerUndo(e) {
		this.say(e, !0);
	}
	say(e, t = !1) {
		let n = this.desk.querySelector("[data-desk-toast]");
		if (!n) return;
		let r = n.querySelector("span");
		r && (r.textContent = e), n.querySelector("button")?.toggleAttribute("hidden", !t), n.hidden = !1, window.clearTimeout(this.undoTimer), this.undoTimer = window.setTimeout(() => n.hidden = !0, Te);
	}
	get canUndo() {
		return this.past.length > 0;
	}
	undo() {
		let e = this.past.pop();
		if (!e) return;
		this.look(e), this.opened = null, this.glide(), this.fitToView(), this.save(), this.callBack(), this.camera.flyTo(e.camera);
		let t = this.desk.querySelector("[data-desk-toast]");
		t && (t.hidden = !0);
	}
	subjectOf(e) {
		return this.boxOf(e)?.dataset.moduleSubject ?? "";
	}
	place(e, t) {
		this.opened === e && (this.opened = null), this.find(e) || this.change(this.withModule(e, t), `${this.subjectOf(e)} foi para a mesa`);
		let n = this.find(e);
		t && n ? this.camera.bringHeadIn(n) : this.arranged ? this.reveal(e, this.find("board")) : this.camera.flyTo({
			x: 0,
			y: 0,
			z: 1
		});
	}
	withModule(e, t) {
		let { width: n, height: r } = this.sizeOf(e), [i, a] = [n / 44, r / 44], o = F(this.camera.at, this.camera.view), s = {
			id: e,
			w: i,
			h: a,
			...t ?? {
				x: Math.round(o.x + (o.w - i) / 2),
				y: Math.round(o.y)
			}
		}, c = !t && this.boxOf(e)?.hasAttribute("data-module-on-desk");
		return {
			modules: [...this.modules, {
				...s,
				...O(s, this.modules)
			}],
			arranged: this.arranged || !c
		};
	}
	takePreset(e, t, n) {
		let r = I(e, this.docks);
		if (!r || r.modules.length === 0) return;
		this.opened = null;
		let i = F(this.camera.at, this.camera.view), a = {
			x: i.x + i.w / 2,
			y: i.y + i.h / 2
		}, o = n ? { modules: fe(this.modules, r.modules, a) } : {
			modules: r.modules,
			docks: r.docks
		};
		this.change({
			...o,
			arranged: !0
		}, n ? `${t} somado à mesa` : `Mesa trocada: ${t}`), this.camera.flyTo(N(j(this.modules), this.camera.view));
	}
	dock(e, t = this.docks) {
		let n = this.find(e) !== void 0, r = t === this.docks || e !== "inbox";
		this.opened === e && (this.opened = null), this.change({
			docks: t,
			modules: r ? this.modules.filter((t) => t.id !== e) : this.modules
		}, `${this.subjectOf(e)} ${n && r ? "saiu da mesa" : "mudou de borda"}`);
	}
	dropOn(e, t, n) {
		this.dock(t, M(this.docks, t, e, this.edges.indexAt(e, t, n)));
	}
	sendAway(e, t) {
		this.windows.send(e, t) || this.say("O navegador bloqueou a janela nova. Libere os pop-ups deste endereço.");
	}
	hasWindow(e) {
		return this.boxOf(e)?.dataset.modulePage !== void 0;
	}
	leaveFor(e) {
		let t = this.find(e);
		if (this.spots.delete(e), this.opened === e && (this.opened = null), !t) {
			this.draw();
			return;
		}
		this.spots.set(e, {
			x: t.x,
			y: t.y
		}), this.change({ modules: this.modules.filter((t) => t.id !== e) }, `${this.subjectOf(e)} foi para outra janela`);
	}
	callBack() {
		for (let { id: e } of this.modules) this.windows.close(e);
	}
	open(e) {
		if (e && this.windows.isAway(e)) {
			this.windows.bringForward(e) || this.say(`${this.subjectOf(e)} está aberto em outra aba`);
			return;
		}
		let t = this.opened;
		this.opened = e === t ? null : e, this.draw(), this.opened ? this.boxOf(this.opened)?.querySelector("[data-desk-do=\"close\"]")?.focus({ preventScroll: !0 }) : t && this.edges.item(t)?.querySelector("button")?.focus({ preventScroll: !0 });
	}
	reveal(e, t) {
		let [n, r] = [this.find(e), this.boxOf(e)];
		!n || !r || (this.camera.flyTo(N(j(t ? [n, t] : [n]), this.camera.view)), r.setAttribute("data-flash", ""), window.setTimeout(() => r.removeAttribute("data-flash"), L));
	}
	onClick(e) {
		let t = e.target;
		if (!this.wide.matches) return;
		let n = t.closest("[data-desk-do]"), [r, i] = [n?.dataset.deskDo, n?.dataset.deskModule];
		if (n?.matches("a")) {
			if (i && this.windows.isAway(i) && n.search) return;
			e.preventDefault();
		}
		if (r === "in" && this.camera.zoom(1.2), r === "out" && this.camera.zoom(1 / 1.2), r === "reset" && this.camera.zoomBack(), r === "all" && this.modules.length > 0 && this.camera.flyTo(N(j(this.modules), this.camera.view)), r === "undo" && this.undo(), r === "place" && i && this.place(i), r === "remove" && i && this.dock(i), r === "apart" && i && this.sendAway(i), r === "dock" && i) {
			let e = n?.dataset.dockTo;
			this.dock(i, M(this.docks, i, e, this.docks[e].length));
		}
		r === "open" && i && (this.find(i) ? this.reveal(i) : (!n?.matches("a") || this.opened !== i) && this.open(i)), r === "close" && this.open(null);
	}
}, U = 8e3, W = 250, ke = 1500;
function G(e) {
	return e.querySelector(":scope > section")?.getAttribute("data-request-key") ?? "";
}
function Ae(e, t) {
	return t !== "" && t !== e;
}
function K() {
	return [...document.querySelectorAll("#gm-inbox > [data-request]")];
}
function q() {
	return document.getElementById("gm-inbox")?.hasAttribute("data-placed") ?? !1;
}
function J(e, t) {
	e.toggleAttribute("data-expanded", t), e.querySelector("[data-request-fold]")?.setAttribute("aria-expanded", t ? "true" : "false");
}
function Y(e) {
	e.removeAttribute("data-fresh"), J(e, !1);
}
function je(e) {
	e.setAttribute("data-flash", ""), window.setTimeout(() => e.removeAttribute("data-flash"), ke);
}
function Me(e) {
	let t = document.querySelector("[data-inbox-said]"), n = e.querySelector(":scope > section")?.getAttribute("aria-label");
	t && n && (t.textContent = `Novo pedido: ${n}`);
}
function Ne() {
	let e = /* @__PURE__ */ new Map(), t = /* @__PURE__ */ new Map(), n = () => {
		if (!document.hidden) {
			for (let [e, n] of t) {
				if (!e.isConnected || !e.hasAttribute("data-fresh")) {
					t.delete(e);
					continue;
				}
				e.hasAttribute("data-expanded") || e.matches(":hover, :focus-within") || (t.set(e, n + W), n + W >= U && Y(e));
			}
			t.size === 0 && i();
		}
	}, r = 0, i = () => {
		window.clearInterval(r), r = 0;
	}, a = (e) => {
		if (Me(e), q()) {
			J(e, !0), je(e);
			return;
		}
		e.style.setProperty("--notice-ms", `${U}ms`), e.setAttribute("data-fresh", ""), t.set(e, 0), r ||= window.setInterval(n, W);
	}, o = (t) => {
		for (let n of K()) {
			let r = n.dataset.request ?? "", i = G(n);
			!t && Ae(e.get(r), i) && a(n), n.querySelector(":scope > section[hidden]") && Y(n), e.set(r, i);
		}
	};
	document.addEventListener("click", (e) => {
		let t = e.target, n = t?.closest("#gm-inbox > [data-request]");
		if (!n || !t) return;
		if (t.closest("[data-request-dismiss]")) return Y(n);
		let r = t.closest(".ds-strike-head") && !t.closest("button, a, input");
		(t.closest("[data-request-fold]") || r) && J(n, !n.hasAttribute("data-expanded"));
	}), new MutationObserver((e) => {
		if (e.some((e) => e.attributeName === "data-placed") && q()) {
			for (let e of K()) e.removeAttribute("data-fresh");
			let e = K().filter((e) => G(e) !== "");
			e[0] && !e.some((e) => e.hasAttribute("data-expanded")) && J(e[0], !0);
		}
		e.some((e) => e.target.closest?.("#gm-inbox")) && o(!1);
	}).observe(document.body, {
		subtree: !0,
		childList: !0,
		attributes: !0,
		attributeFilter: ["data-request-key", "data-placed"]
	}), o(!0);
}
//#endregion
//#region serve/web/assets/src/lib/turn-juice.ts
function X(e) {
	return !!e && typeof e.animate == "function";
}
function Z(e, t) {
	if (!X(e)) return;
	let n = e.getBoundingClientRect();
	if (n.width === 0 || n.height === 0) return;
	let r = getComputedStyle(e), i = document.createElement("div");
	i.setAttribute("aria-hidden", "true"), i.setAttribute("data-vital-blink", t.curou ? "curou" : "feriu"), i.style.cssText = [
		"position:fixed",
		`top:${n.top}px`,
		`left:${n.left}px`,
		`width:${n.width}px`,
		`height:${n.height}px`,
		`border-radius:${r.borderRadius}`,
		"pointer-events:none",
		"z-index:40",
		`background:${r.getPropertyValue(t.curou ? "--ds-map-green" : "--ds-map-danger")}`
	].join(";"), document.body.appendChild(i), i.animate([{ opacity: .45 }, { opacity: 0 }], {
		duration: 380,
		easing: "ease-out"
	}).finished.then(() => i.remove()).catch(() => i.remove());
}
function Pe(e) {
	X(e) && e.animate([
		{
			transform: "scale(1)",
			boxShadow: "0 0 0 0 transparent"
		},
		{
			transform: "scale(1.015)",
			boxShadow: "0 0 14px 2px color-mix(in oklch, var(--ds-map-gold) 45%, transparent)",
			offset: .4
		},
		{
			transform: "scale(1)",
			boxShadow: "0 0 0 0 transparent"
		}
	], {
		duration: 250,
		easing: "ease-out"
	});
}
function Fe(e) {
	X(e) && e.animate([{
		opacity: 0,
		transform: "scale(0.92)"
	}, {
		opacity: 1,
		transform: "scale(1)"
	}], {
		duration: 150,
		easing: "ease-out"
	});
}
//#endregion
//#region serve/web/assets/src/lib/token-move.ts
function Q(e) {
	if (!e) return null;
	let t = /--col:\s*(-?\d+)/.exec(e), n = /--lin:\s*(-?\d+)/.exec(e);
	return !t || !n ? null : {
		col: Number(t[1]),
		lin: Number(n[1])
	};
}
function Ie(e, t, n, r) {
	if (!X(e)) return;
	let i = (t.col - n.col) * r, a = (t.lin - n.lin) * r;
	i === 0 && a === 0 || e.animate([{ transform: `translate(${i}px, ${a}px)` }, { transform: "translate(0, 0)" }], {
		duration: 200,
		easing: "cubic-bezier(0.22, 1, 0.36, 1)"
	});
}
//#endregion
//#region serve/web/assets/src/table.ts
var Le = "(prefers-reduced-motion: reduce)";
function Re(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "style") continue;
			let t = e.target;
			if (!t.classList?.contains("board-token") || t.classList.contains("board-token-ghost")) continue;
			let n = Q(e.oldValue), r = Q(t.getAttribute("style"));
			if (!n || !r) continue;
			let i = Number.parseFloat(getComputedStyle(t).getPropertyValue("--quadrado"));
			!Number.isFinite(i) || i <= 0 || Ie(t, n, r, i);
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeOldValue: !0,
		attributeFilter: ["style"]
	});
}
function ze(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "aria-valuenow") continue;
			let t = e.target, n = Number(e.oldValue), r = Number(t.getAttribute("aria-valuenow"));
			if (!Number.isFinite(n) || !Number.isFinite(r) || n === r) continue;
			let i = t.closest("li, .ds-row");
			i && requestAnimationFrame(() => Z(i, { curou: r > n }));
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeOldValue: !0,
		attributeFilter: ["aria-valuenow"]
	});
}
function Be(e) {
	let t = /^\s*(-?\d+)\s*\//.exec(e ?? "");
	return t ? Number(t[1]) : null;
}
function Ve(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			let t = e.target, n = t.parentElement;
			if (!n?.hasAttribute("data-vital")) continue;
			let r = Be(e.oldValue), i = Be(t.textContent);
			if (r === null || i === null || r === i) continue;
			let a = n.parentElement;
			a && requestAnimationFrame(() => Z(a, { curou: i > r }));
		}
	}).observe(document.body, {
		subtree: !0,
		characterData: !0,
		characterDataOldValue: !0
	});
}
function He(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "aria-current") continue;
			let t = e.target;
			t.getAttribute("aria-current") === "true" && Pe(t);
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeFilter: ["aria-current"]
	});
}
function Ue(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) for (let t of e.addedNodes) {
			if (t.nodeType !== Node.ELEMENT_NODE) continue;
			let e = t, n = e.matches("[data-condicao]") ? [e] : [...e.querySelectorAll("[data-condicao]")];
			for (let e of n) Fe(e);
		}
	}).observe(document.body, {
		subtree: !0,
		childList: !0
	});
}
var $ = window.matchMedia(Le);
Re($), ze($), Ve($), He($), Ue($), re(), Ne(), De(), oe(), n();
//#endregion
