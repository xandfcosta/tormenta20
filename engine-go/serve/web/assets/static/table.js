//#region serve/web/assets/src/lib/float-card.ts
var e = "t20-float-card", t = "t20-float-fold-once", n = 12;
function r(e) {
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
function i(e, t, n) {
	return {
		x: Math.min(Math.max(0, e.x), Math.max(0, n.width - t.width)),
		y: Math.min(Math.max(0, e.y), Math.max(0, n.height - t.height))
	};
}
function a() {
	return document.querySelector("[data-float]");
}
function o(e) {
	return getComputedStyle(e).position === "fixed";
}
var s = null;
function c(e, t) {
	e.style.setProperty("--float-x", `${t.x}px`), e.style.setProperty("--float-y", `${t.y}px`), s = t;
}
function l(e) {
	return s !== null && e.hasAttribute("data-float") && !e.style.getPropertyValue("--float-y");
}
function u(t, a) {
	let o = t.getBoundingClientRect(), s = {
		width: window.innerWidth,
		height: window.innerHeight
	}, l = {
		x: s.width - o.width - n,
		y: s.height - o.height - n
	};
	c(t, i(r(a.getItem(e)) ?? l, o, s));
}
function d(e, n) {
	let r = n.getItem(t) !== null;
	e.toggleAttribute("data-folded", r), e.querySelector("[data-float-fold]")?.setAttribute("aria-expanded", r ? "false" : "true");
}
function f(e, t) {
	d(e, t), s && l(e) && c(e, s);
}
function p(e) {
	let n = a();
	if (!n) {
		e.removeItem(t);
		return;
	}
	d(n, e), o(n) && u(n, e);
}
function m(n = window.localStorage) {
	let r = null;
	document.addEventListener("pointerdown", (e) => {
		let t = e.target?.closest("[data-float-handle]"), n = t?.closest("[data-float]");
		if (!n || !o(n) || e.target.closest("button, a, input")) return;
		let i = n.getBoundingClientRect();
		r = {
			card: n,
			dx: e.clientX - i.left,
			dy: e.clientY - i.top,
			pointer: e.pointerId
		}, t.setPointerCapture(e.pointerId), n.dataset.dragging = "", e.preventDefault();
	}), document.addEventListener("pointermove", (e) => {
		if (!r || e.pointerId !== r.pointer) return;
		let t = {
			x: e.clientX - r.dx,
			y: e.clientY - r.dy
		};
		c(r.card, i(t, r.card.getBoundingClientRect(), {
			width: window.innerWidth,
			height: window.innerHeight
		}));
	});
	let s = (t) => {
		if (!r || t.pointerId !== r.pointer) return;
		let i = r.card.getBoundingClientRect();
		n.setItem(e, JSON.stringify({
			x: Math.round(i.left),
			y: Math.round(i.top)
		})), delete r.card.dataset.dragging, r = null;
	};
	document.addEventListener("pointerup", s), document.addEventListener("pointercancel", s), document.addEventListener("click", (e) => {
		let r = e.target?.closest("[data-float-fold]")?.closest("[data-float]");
		r && (r.hasAttribute("data-folded") ? n.removeItem(t) : n.setItem(t, "1"), p(n));
	});
	let u = 0, d = () => {
		u ||= requestAnimationFrame(() => {
			u = 0, p(n);
		});
	}, m = new ResizeObserver(d), h = () => {
		let e = a();
		e && (f(e, n), m.observe(e)), d();
	};
	new MutationObserver(h).observe(document.body, {
		subtree: !0,
		childList: !0
	}), new MutationObserver((e) => {
		e.some((e) => l(e.target)) && h();
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeFilter: ["style"]
	}), window.addEventListener("resize", d), h();
}
//#endregion
//#region serve/web/assets/src/lib/desk-layout.ts
var h = [
	"queue",
	"board",
	"inbox"
], g = {
	w: 5,
	h: 4
}, _ = 8, ee = 56, te = 60, v = {
	min: .25,
	max: 1.5
};
function y(e, t) {
	return e.x < t.x + t.w && t.x < e.x + e.w && e.y < t.y + t.h && t.y < e.y + e.h;
}
function b(e, t) {
	let n = (n, r) => !t.some((t) => y({
		...e,
		x: n,
		y: r
	}, t));
	if (n(e.x, e.y)) return {
		x: e.x,
		y: e.y
	};
	for (let t = 1; t < te; t++) {
		let r = x(e, t).filter((e) => n(e.x, e.y));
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
function x(e, t) {
	let n = [];
	for (let r = -t; r <= t; r++) for (let i = -t; i <= t; i++) Math.max(Math.abs(r), Math.abs(i)) === t && n.push({
		x: e.x + r,
		y: e.y + i,
		far: Math.hypot(r, i)
	});
	return n;
}
function S(e, t, n) {
	let r = e.map((e) => ({ ...e })), i = r.find((e) => e.id === t);
	if (!i) return r;
	let a = { ...i };
	return i.w = Math.max(g.w, n.w), i.h = Math.max(g.h, n.h), C(r, i, a, i), r;
}
function C(e, t, n, r) {
	for (let i of e) {
		if (i === t || i === r || !y(t, i)) continue;
		let a = { ...i };
		n.x + n.w <= i.x ? i.x = t.x + t.w : i.y = t.y + t.h, C(e, i, a, r);
	}
}
function w(e) {
	let t = Math.min(...e.map((e) => e.x)), n = Math.min(...e.map((e) => e.y));
	return {
		x: t,
		y: n,
		w: Math.max(...e.map((e) => e.x + e.w)) - t,
		h: Math.max(...e.map((e) => e.y + e.h)) - n
	};
}
function ne(e, t) {
	let n = (e) => (e - 8) / 44, r = Math.max(g.h, n(e.height)), i = t ? _ : ee / 44;
	return [{
		id: "queue",
		x: 0,
		y: 0,
		w: _,
		h: r
	}, {
		id: "board",
		x: i,
		y: 0,
		w: Math.max(g.w, n(e.width) - i),
		h: r
	}];
}
function T(e, t) {
	let [n, r] = [e.w * 44 + 8, e.h * 44 + 8], i = E(Math.min(1, t.width / n, t.height / r));
	return {
		z: i,
		x: (t.width - n * i) / 2 - e.x * 44 * i,
		y: (t.height - r * i) / 2 - e.y * 44 * i
	};
}
function re(e, t, n) {
	let r = E(t), i = r / e.z;
	return {
		z: r,
		x: n.x - (n.x - e.x) * i,
		y: n.y - (n.y - e.y) * i
	};
}
function E(e) {
	return Math.max(v.min, Math.min(v.max, e));
}
function D(e, t) {
	let n = 44 * e.z;
	return {
		x: -e.x / n,
		y: -e.y / n,
		w: t.width / n,
		h: t.height / n
	};
}
function O(e, t, n) {
	let r = e.filter((e) => e.id !== t.id), i = { ...t };
	for (; r.some((e) => y(i, e));) i.x += n.x, i.y += n.y;
	return e.map((e) => e.id === t.id ? i : e);
}
function k(e) {
	try {
		let t = JSON.parse(e ?? "null");
		if (!t) return null;
		let n = t.modules.flatMap((e) => [
			e.x,
			e.y,
			e.w,
			e.h
		]).concat(t.camera.x, t.camera.y, t.camera.z), r = t.modules.every((e) => h.includes(e.id)), i = ["queue", "board"].every((e) => t.modules.some((t) => t.id === e));
		return r && i && n.every(Number.isFinite) && t.camera.z > 0 ? t : null;
	} catch {
		return null;
	}
}
//#endregion
//#region serve/web/assets/src/lib/desk-camera.ts
var A = 260, j = 1200, ie = 40;
function M(e, t) {
	let n = (r) => {
		window.removeEventListener("pointermove", e), window.removeEventListener("pointerup", n), window.removeEventListener("pointercancel", n), t(r);
	};
	window.addEventListener("pointermove", e), window.addEventListener("pointerup", n), window.addEventListener("pointercancel", n);
}
var ae = class {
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
	draw() {
		let { x: e, y: t, z: n } = this.at;
		this.world.style.transform = `translate(${Math.round(e)}px, ${Math.round(t)}px) scale(${n})`, this.desk.style.setProperty("--desk-cell", `${44 * n}px`), this.desk.style.setProperty("--desk-x", `${e + 8 / 2 * n}px`), this.desk.style.setProperty("--desk-y", `${t + 8 / 2 * n}px`);
		let r = this.desk.querySelector("[data-desk-do=\"reset\"]");
		r && (r.textContent = `${Math.round(n * 100)}%`, r.setAttribute("aria-label", `Zoom da mesa: ${Math.round(n * 100)}%. Voltar a 100%`)), this.drawMinimap();
	}
	drawMinimap() {
		let e = this.desk.querySelector("[data-desk-mini]");
		if (!e) return;
		let t = D(this.at, this.view), n = this.around.modules(), r = w([...n, t]);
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
		this.land(), this.look(re(this.at, e, t));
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
			let o = Math.min(1, Math.max(0, (a - r) / A)), s = 1 - (1 - o) ** 3, c = (e, t) => e + (t - e) * s;
			this.look({
				x: c(n.x, e.x),
				y: c(n.y, e.y),
				z: c(n.z, e.z)
			}), o < 1 ? requestAnimationFrame(i) : this.destination = null;
		};
		requestAnimationFrame(i);
	}
	openMinimap() {
		this.desk.setAttribute("data-stirred", ""), window.clearTimeout(this.minimapTimer), this.minimapTimer = window.setTimeout(() => this.desk.removeAttribute("data-stirred"), j);
	}
	nameOwner(e) {
		this.desk.setAttribute("data-owner", e);
		let t = this.desk.querySelector("[data-desk-hud]");
		t && (t.textContent = e === "desk" ? "Mexendo na mesa" : "Mexendo no mapa"), window.clearTimeout(this.ownerTimer), this.ownerTimer = window.setTimeout(() => this.desk.removeAttribute("data-owner"), j);
	}
	bringHeadIn(e) {
		let { x: t, y: n, z: r } = this.at, [i, a] = [(e.x * 44 + 8) * r + t, (e.y * 44 + 8) * r + n], o = Math.min((e.w * 44 - 8) * r, this.view.width - 16), s = (e, t, n) => Math.max(0, 8 - e) + Math.min(0, n - 8 - (e + t)), [c, l] = [s(i, o, this.view.width), s(a, ie * r, this.view.height)];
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
		r(e), M(r, () => {});
	}
}, N = "t20:gm-desk", oe = "(min-width: 64rem)", se = 5, P = 220, ce = 260, le = 6e3, F = 40, I = {
	queue: "A Fila",
	board: "O Tabuleiro",
	inbox: "O módulo das notificações"
};
function L() {
	return document.activeElement?.closest("input, textarea, select, [contenteditable]") != null;
}
function R(e = window.localStorage) {
	let t = document.querySelector("[data-desk]"), n = t?.querySelector("[data-desk-world]");
	t && n && new z(t, n, e).start();
}
var z = class {
	modules = [];
	past = [];
	arranged = !1;
	saveTimer = 0;
	glideTimer = 0;
	undoTimer = 0;
	wheelTimer = 0;
	wheelOwner = null;
	camera;
	wide = window.matchMedia(oe);
	constructor(e, t, n) {
		this.desk = e, this.world = t, this.storage = n, this.camera = new ae(e, t, {
			modules: () => this.shown(),
			moved: () => this.saveSoon()
		});
	}
	start() {
		let e = k(this.storage.getItem(N));
		this.arranged = e !== null, e && (this.modules = e.modules, this.camera.at = e.camera), new ResizeObserver(() => this.fitToView()).observe(this.desk), new MutationObserver(() => this.onQueueToggled()).observe(this.desk, {
			attributes: !0,
			attributeFilter: ["class"]
		}), this.wide.addEventListener("change", () => this.fitToView()), this.desk.addEventListener("wheel", (e) => this.onWheel(e), {
			passive: !1,
			capture: !0
		}), this.desk.addEventListener("pointerdown", (e) => this.onPointerDown(e), !0), this.desk.addEventListener("auxclick", (e) => e.button === 1 && e.preventDefault()), document.addEventListener("click", (e) => this.onClick(e), !0), window.addEventListener("keydown", (e) => this.onKeyDown(e), !0), window.addEventListener("keyup", (e) => e.code === "Space" && this.releaseHand()), window.addEventListener("blur", () => this.releaseHand()), window.addEventListener("pagehide", () => this.saveTimer && this.save()), this.fitToView();
	}
	fitToView() {
		this.wide.matches && !this.arranged && this.camera.view.height > 0 && (this.modules = ne(this.camera.view, this.queueIsOpen())), this.draw();
	}
	queueIsOpen() {
		return !this.desk.classList.contains("ds-gm-no-queue");
	}
	onQueueToggled() {
		let e = this.find("queue");
		this.arranged && e && this.queueIsOpen() && (this.modules = this.movedTo(e)), this.fitToView();
	}
	boxOf(e) {
		return this.world.querySelector(`[data-module="${e}"]`);
	}
	find(e) {
		return this.modules.find((t) => t.id === e);
	}
	shown() {
		return this.modules.filter((e) => this.boxOf(e.id)?.offsetParent != null);
	}
	draw() {
		if (this.seatInbox(), !(!this.wide.matches || this.modules.length === 0)) {
			this.desk.setAttribute("data-desk-ready", "");
			for (let e of this.modules) {
				let t = this.boxOf(e.id);
				t && !t.hasAttribute("data-moving") && this.put(t, e);
			}
			this.camera.draw();
		}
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
		this.arranged && (window.clearTimeout(this.saveTimer), this.saveTimer = window.setTimeout(() => this.save(), P));
	}
	save() {
		window.clearTimeout(this.saveTimer), this.saveTimer = 0, this.storage.setItem(N, JSON.stringify({
			modules: this.modules,
			camera: this.camera.resting
		}));
	}
	rearrange(e, t) {
		this.past = [...this.past, {
			modules: this.modules,
			camera: this.camera.resting
		}].slice(-F), this.modules = e, this.arranged = !0, this.glide(), this.draw(), this.save(), this.offerUndo(t);
	}
	glide() {
		this.world.setAttribute("data-gliding", ""), window.clearTimeout(this.glideTimer), this.glideTimer = window.setTimeout(() => this.world.removeAttribute("data-gliding"), ce);
	}
	offerUndo(e) {
		let t = this.desk.querySelector("[data-desk-toast]");
		if (!t) return;
		let n = t.querySelector("span");
		n && (n.textContent = e), t.hidden = !1, window.clearTimeout(this.undoTimer), this.undoTimer = window.setTimeout(() => t.hidden = !0, le);
	}
	undo() {
		let e = this.past.pop();
		if (!e) return;
		this.modules = e.modules, this.glide(), this.draw(), this.save(), this.camera.flyTo(e.camera);
		let t = this.desk.querySelector("[data-desk-toast]");
		t && (t.hidden = !0);
	}
	seatInbox() {
		let e = document.getElementById("gm-inbox"), t = this.boxOf("inbox"), n = document.querySelector(".ds-gm-foot");
		if (!e || !t || !n) return;
		let r = this.wide.matches && this.find("inbox") !== void 0, i = r ? t.querySelector("[data-desk-body]") : n;
		t.toggleAttribute("data-placed", r), !(!i || e.parentElement === i) && (r && e.querySelector("[data-inbox-close]")?.click(), i.append(e), e.toggleAttribute("data-placed", r));
	}
	placeInbox() {
		let e = D(this.camera.at, this.camera.view), t = {
			id: "inbox",
			x: Math.round(e.x + e.w / 2 - 4),
			y: Math.round(e.y),
			w: 9,
			h: 11
		};
		this.rearrange([...this.modules, {
			...t,
			...b(t, this.modules)
		}], "As notificações foram para a mesa"), this.reveal("inbox");
	}
	reveal(e) {
		let [t, n] = [this.find(e), this.boxOf(e)];
		!t || !n || (this.camera.flyTo(T(t, this.camera.view)), n.setAttribute("data-flash", ""), window.setTimeout(() => n.removeAttribute("data-flash"), j));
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
		if (!this.wide.matches || e.target.closest("dialog, [popover]") || (this.wheelOwner ??= this.ownerOf(e), window.clearTimeout(this.wheelTimer), this.wheelTimer = window.setTimeout(() => this.wheelOwner = null, P), this.wheelOwner === "module")) return;
		if (e.preventDefault(), this.wheelOwner === "map") {
			e.target.closest(".board-scene") && this.camera.nameOwner("map");
			return;
		}
		e.stopPropagation();
		let t = e.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : 1;
		e.ctrlKey || e.metaKey ? this.camera.zoomAt(e, Math.exp(-Math.max(-60, Math.min(60, e.deltaY * t)) / 300)) : this.camera.pan(-e.deltaX * t, -e.deltaY * t);
	}
	onPointerDown(e) {
		let t = e.target;
		if (!this.wide.matches || t.closest("dialog, [popover]")) return;
		let n = e.button === 0 && (t === this.desk || t === this.world);
		if (e.button === 1 || n || e.button === 0 && this.desk.hasAttribute("data-hand")) {
			this.grabDesk(e);
			return;
		}
		if (e.button !== 0) return;
		let r = t.closest("[data-desk-mini]");
		if (r) {
			this.camera.followMinimap(e, r);
			return;
		}
		let i = t.closest("[data-module]")?.getAttribute("data-module");
		i && (t.closest("[data-desk-size]") ? this.grabModule(e, i, !0) : t.closest(".ds-desk-head") && !t.closest("button:not([data-desk-grip])") && this.grabModule(e, i, !1));
	}
	grabDesk(e) {
		e.preventDefault(), e.stopPropagation(), this.desk.setAttribute("data-panning", "");
		let t = {
			x: e.clientX,
			y: e.clientY
		};
		M((e) => {
			this.camera.pan(e.clientX - t.x, e.clientY - t.y), t = {
				x: e.clientX,
				y: e.clientY
			};
		}, () => this.desk.removeAttribute("data-panning"));
	}
	grabModule(e, t, n) {
		let [r, i] = [this.find(t), this.boxOf(t)], a = this.world.querySelector("[data-desk-ghost]");
		if (!r || !i || !a) return;
		e.preventDefault();
		let o = this.camera.onDesk(e), s = null;
		M((c) => {
			if (!s && Math.hypot(c.clientX - e.clientX, c.clientY - e.clientY) < se) return;
			let l = this.camera.onDesk(c), [u, d] = [(l.x - o.x) / 44, (l.y - o.y) / 44];
			i.setAttribute("data-moving", ""), this.glide(), a.hidden = !1;
			let f = n ? {
				...r,
				w: Math.max(3, r.w + u),
				h: Math.max(3, r.h + d)
			} : {
				...r,
				x: r.x + u,
				y: r.y + d
			};
			s = n ? S(this.modules, t, {
				w: Math.round(f.w),
				h: Math.round(f.h)
			}) : this.movedTo(f);
			for (let e of s) {
				let n = e.id === t ? a : this.boxOf(e.id);
				n && this.put(n, e);
			}
			this.put(i, f);
		}, (e) => {
			if (i.removeAttribute("data-moving"), a.hidden = !0, !s || e.type === "pointercancel") {
				this.draw();
				return;
			}
			this.rearrange(s, `${I[t]} mudou de ${n ? "tamanho" : "lugar"}`);
			let r = this.find(t);
			r && this.camera.bringHeadIn(r);
		});
	}
	movedTo(e) {
		let t = this.modules.filter((t) => t.id !== e.id), n = b({
			...e,
			x: Math.round(e.x),
			y: Math.round(e.y)
		}, t);
		return this.modules.map((t) => t.id === e.id ? {
			...t,
			...n
		} : t);
	}
	onClick(e) {
		let t = e.target;
		if (!this.wide.matches) return;
		if (t.closest("[aria-controls=\"gm-inbox\"]") && this.find("inbox")) {
			e.preventDefault(), e.stopPropagation(), this.reveal("inbox");
			return;
		}
		let n = t.closest("[data-desk-do]")?.getAttribute("data-desk-do");
		n === "in" && this.camera.zoom(1.2), n === "out" && this.camera.zoom(1 / 1.2), n === "reset" && this.camera.zoomBack(), n === "all" && this.camera.flyTo(T(w(this.shown()), this.camera.view)), n === "undo" && this.undo(), n === "place-inbox" && this.placeInbox(), n === "unplace-inbox" && this.rearrange(this.modules.filter((e) => e.id !== "inbox"), "As notificações voltaram para o sino");
	}
	onKeyDown(e) {
		if (!this.wide.matches || L() || document.querySelector("dialog[open], :popover-open")) return;
		if (e.key.toLowerCase() === "z" && (e.ctrlKey || e.metaKey) && !e.shiftKey) {
			if (this.past.length === 0) return;
			e.preventDefault(), this.undo();
			return;
		}
		let t = document.activeElement?.closest("[data-desk-grip]");
		if (t) {
			this.moveByKey(e, t.closest("[data-module]")?.getAttribute("data-module"));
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
		}[e.key], this.find(t)];
		if (!n || !r) return;
		if (e.preventDefault(), e.stopPropagation(), e.shiftKey) {
			this.rearrange(S(this.modules, t, {
				w: r.w + n.x,
				h: r.h + n.y
			}), `${I[t]} mudou de tamanho`);
			return;
		}
		let i = {
			...r,
			x: r.x + n.x,
			y: r.y + n.y
		};
		this.rearrange(O(this.modules, i, n), `${I[t]} mudou de lugar`), this.camera.bringHeadIn(this.find(t) ?? i);
	}
}, B = 8e3, V = 250, H = 1500;
function U(e) {
	return e.querySelector(":scope > section")?.getAttribute("data-request-key") ?? "";
}
function ue(e, t) {
	return t !== "" && t !== e;
}
function W() {
	return [...document.querySelectorAll("#gm-inbox > [data-request]")];
}
function G() {
	return document.getElementById("gm-inbox")?.matches("[data-open], [data-placed]") ?? !1;
}
function K(e, t) {
	e.toggleAttribute("data-expanded", t), e.querySelector("[data-request-fold]")?.setAttribute("aria-expanded", t ? "true" : "false");
}
function q(e) {
	e.removeAttribute("data-fresh"), K(e, !1);
}
function de(e) {
	e.setAttribute("data-flash", ""), window.setTimeout(() => e.removeAttribute("data-flash"), H);
}
function fe(e) {
	let t = document.querySelector("[data-inbox-said]"), n = e.querySelector(":scope > section")?.getAttribute("aria-label");
	t && n && (t.textContent = `Novo pedido: ${n}`);
}
function pe() {
	let e = /* @__PURE__ */ new Map(), t = /* @__PURE__ */ new Map(), n = () => {
		if (!document.hidden) {
			for (let [e, n] of t) {
				if (!e.isConnected || !e.hasAttribute("data-fresh")) {
					t.delete(e);
					continue;
				}
				e.hasAttribute("data-expanded") || e.matches(":hover, :focus-within") || (t.set(e, n + V), n + V >= B && q(e));
			}
			t.size === 0 && i();
		}
	}, r = 0, i = () => {
		window.clearInterval(r), r = 0;
	}, a = (e) => {
		if (fe(e), G()) {
			K(e, !0), de(e);
			return;
		}
		e.style.setProperty("--notice-ms", `${B}ms`), e.setAttribute("data-fresh", ""), t.set(e, 0), r ||= window.setInterval(n, V);
	}, o = (t) => {
		for (let n of W()) {
			let r = n.dataset.request ?? "", i = U(n);
			!t && ue(e.get(r), i) && a(n), n.querySelector(":scope > section[hidden]") && q(n), e.set(r, i);
		}
	};
	document.addEventListener("click", (e) => {
		let t = e.target, n = t?.closest("#gm-inbox > [data-request]");
		if (!n || !t) return;
		if (t.closest("[data-request-dismiss]")) return q(n);
		let r = t.closest(".ds-strike-head") && !t.closest("button, a, input");
		(t.closest("[data-request-fold]") || r) && K(n, !n.hasAttribute("data-expanded"));
	}), new MutationObserver((e) => {
		if (e.some((e) => e.attributeName === "data-open" || e.attributeName === "data-placed") && G()) {
			for (let e of W()) e.removeAttribute("data-fresh");
			let e = W().filter((e) => U(e) !== "");
			e[0] && !e.some((e) => e.hasAttribute("data-expanded")) && K(e[0], !0);
		}
		e.some((e) => e.target.closest?.("#gm-inbox")) && o(!1);
	}).observe(document.body, {
		subtree: !0,
		childList: !0,
		attributes: !0,
		attributeFilter: [
			"data-request-key",
			"data-open",
			"data-placed"
		]
	}), o(!0);
}
//#endregion
//#region serve/web/assets/src/lib/turn-juice.ts
function J(e) {
	return !!e && typeof e.animate == "function";
}
function Y(e, t) {
	if (!J(e)) return;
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
function me(e) {
	J(e) && e.animate([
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
function he(e) {
	J(e) && e.animate([{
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
function X(e) {
	if (!e) return null;
	let t = /--col:\s*(-?\d+)/.exec(e), n = /--lin:\s*(-?\d+)/.exec(e);
	return !t || !n ? null : {
		col: Number(t[1]),
		lin: Number(n[1])
	};
}
function ge(e, t, n, r) {
	if (!J(e)) return;
	let i = (t.col - n.col) * r, a = (t.lin - n.lin) * r;
	i === 0 && a === 0 || e.animate([{ transform: `translate(${i}px, ${a}px)` }, { transform: "translate(0, 0)" }], {
		duration: 200,
		easing: "cubic-bezier(0.22, 1, 0.36, 1)"
	});
}
//#endregion
//#region serve/web/assets/src/table.ts
var _e = "(prefers-reduced-motion: reduce)";
function ve(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "style") continue;
			let t = e.target;
			if (!t.classList?.contains("board-token") || t.classList.contains("board-token-ghost")) continue;
			let n = X(e.oldValue), r = X(t.getAttribute("style"));
			if (!n || !r) continue;
			let i = Number.parseFloat(getComputedStyle(t).getPropertyValue("--quadrado"));
			!Number.isFinite(i) || i <= 0 || ge(t, n, r, i);
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeOldValue: !0,
		attributeFilter: ["style"]
	});
}
function Z(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "aria-valuenow") continue;
			let t = e.target, n = Number(e.oldValue), r = Number(t.getAttribute("aria-valuenow"));
			if (!Number.isFinite(n) || !Number.isFinite(r) || n === r) continue;
			let i = t.closest("li, .ds-row");
			i && requestAnimationFrame(() => Y(i, { curou: r > n }));
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeOldValue: !0,
		attributeFilter: ["aria-valuenow"]
	});
}
function Q(e) {
	let t = /^\s*(-?\d+)\s*\//.exec(e ?? "");
	return t ? Number(t[1]) : null;
}
function ye(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			let t = e.target, n = t.parentElement;
			if (!n?.hasAttribute("data-vital")) continue;
			let r = Q(e.oldValue), i = Q(t.textContent);
			if (r === null || i === null || r === i) continue;
			let a = n.parentElement;
			a && requestAnimationFrame(() => Y(a, { curou: i > r }));
		}
	}).observe(document.body, {
		subtree: !0,
		characterData: !0,
		characterDataOldValue: !0
	});
}
function be(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "aria-current") continue;
			let t = e.target;
			t.getAttribute("aria-current") === "true" && me(t);
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeFilter: ["aria-current"]
	});
}
function xe(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) for (let t of e.addedNodes) {
			if (t.nodeType !== Node.ELEMENT_NODE) continue;
			let e = t, n = e.matches("[data-condicao]") ? [e] : [...e.querySelectorAll("[data-condicao]")];
			for (let e of n) he(e);
		}
	}).observe(document.body, {
		subtree: !0,
		childList: !0
	});
}
var $ = window.matchMedia(_e);
ve($), Z($), ye($), be($), xe($), m(), pe(), R();
//#endregion
