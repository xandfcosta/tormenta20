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
	"left",
	"top",
	"bottom",
	"right"
], g = {
	w: 5,
	h: 4
}, _ = 8, ee = 60, v = {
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
	for (let t = 1; t < ee; t++) {
		let r = te(e, t).filter((e) => n(e.x, e.y));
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
function te(e, t) {
	let n = [];
	for (let r = -t; r <= t; r++) for (let i = -t; i <= t; i++) Math.max(Math.abs(r), Math.abs(i)) === t && n.push({
		x: e.x + r,
		y: e.y + i,
		far: Math.hypot(r, i)
	});
	return n;
}
function x(e, t, n) {
	let r = e.map((e) => ({ ...e })), i = r.find((e) => e.id === t);
	if (!i) return r;
	let a = { ...i };
	return i.w = Math.max(g.w, n.w), i.h = Math.max(g.h, n.h), S(r, i, a, i), r;
}
function S(e, t, n, r) {
	for (let i of e) {
		if (i === t || i === r || !y(t, i)) continue;
		let a = { ...i };
		n.x + n.w <= i.x ? i.x = t.x + t.w : i.y = t.y + t.h, S(e, i, a, r);
	}
}
function C(e) {
	let t = Math.min(...e.map((e) => e.x)), n = Math.min(...e.map((e) => e.y));
	return {
		x: t,
		y: n,
		w: Math.max(...e.map((e) => e.x + e.w)) - t,
		h: Math.max(...e.map((e) => e.y + e.h)) - n
	};
}
function ne(e, t) {
	let n = (e) => (e - 8) / 44, r = Math.max(g.h, n(e.height)), i = t.includes("queue") ? _ : 0;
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
	}].filter((e) => t.includes(e.id));
}
function w(e, t, n, r) {
	let i = (n) => e[n].filter((e) => e !== t);
	return {
		left: i("left"),
		top: i("top"),
		bottom: i("bottom"),
		right: i("right"),
		[n]: i(n).toSpliced(r, 0, t)
	};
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
function ie(e, t, n) {
	let r = e.filter((e) => e.id !== t.id), i = { ...t };
	for (; r.some((e) => y(i, e));) i.x += n.x, i.y += n.y;
	return e.map((e) => e.id === t.id ? i : e);
}
function O(e, t) {
	try {
		let n = JSON.parse(e ?? "null");
		if (!n) return null;
		let r = h.flatMap((e) => t[e]), i = n.modules.filter((e) => r.includes(e.id));
		if (!i.flatMap((e) => [
			e.x,
			e.y,
			e.w,
			e.h
		]).concat(n.camera.x, n.camera.y, n.camera.z).every(Number.isFinite) || n.camera.z <= 0) return null;
		let a = t;
		for (let e of h) for (let t of n.docks?.[e] ?? []) r.includes(t) && (a = w(a, t, e, r.length));
		return {
			modules: i,
			camera: n.camera,
			docks: a,
			arranged: n.arranged ?? !0
		};
	} catch {
		return null;
	}
}
//#endregion
//#region serve/web/assets/src/lib/desk-camera.ts
var k = 260, A = 1200, ae = 40;
function j(e, t) {
	let n = (r) => {
		window.removeEventListener("pointermove", e), window.removeEventListener("pointerup", n), window.removeEventListener("pointercancel", n), t(r);
	};
	window.addEventListener("pointermove", e), window.addEventListener("pointerup", n), window.addEventListener("pointercancel", n);
}
var oe = class {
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
		let t = D(this.at, this.view), n = this.around.modules(), r = C([...n, t]);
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
			let o = Math.min(1, Math.max(0, (a - r) / k)), s = 1 - (1 - o) ** 3, c = (e, t) => e + (t - e) * s;
			this.look({
				x: c(n.x, e.x),
				y: c(n.y, e.y),
				z: c(n.z, e.z)
			}), o < 1 ? requestAnimationFrame(i) : this.destination = null;
		};
		requestAnimationFrame(i);
	}
	openMinimap() {
		this.desk.setAttribute("data-stirred", ""), window.clearTimeout(this.minimapTimer), this.minimapTimer = window.setTimeout(() => this.desk.removeAttribute("data-stirred"), A);
	}
	nameOwner(e) {
		this.desk.setAttribute("data-owner", e);
		let t = this.desk.querySelector("[data-desk-hud]");
		t && (t.textContent = e === "desk" ? "Mexendo na mesa" : "Mexendo no mapa"), window.clearTimeout(this.ownerTimer), this.ownerTimer = window.setTimeout(() => this.desk.removeAttribute("data-owner"), A);
	}
	bringHeadIn(e) {
		let { x: t, y: n, z: r } = this.at, [i, a] = [(e.x * 44 + 8) * r + t, (e.y * 44 + 8) * r + n], o = Math.min((e.w * 44 - 8) * r, this.view.width - 16), s = (e, t, n) => Math.max(0, 8 - e) + Math.min(0, n - 8 - (e + t)), [c, l] = [s(i, o, this.view.width), s(a, ae * r, this.view.height)];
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
		r(e), j(r, () => {});
	}
}, M = 8, se = class {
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
		return h.find((t) => this.item(e)?.closest(`[data-dock="${t}"]`));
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
	seat(e, t, n) {
		for (let r of h) {
			let i = this.dock(r);
			i && e[r].forEach((e, r) => {
				let a = this.item(e);
				a && (i.children[r] !== a && i.insertBefore(a, i.children[r] ?? null), a.hidden = t.has(e) && !a.querySelector("[aria-controls]"), a.querySelector("[data-desk-do=\"open\"]")?.setAttribute("aria-expanded", n === e ? "true" : "false"));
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
		t.dataset.side = this.sideOf("inbox"), r && (t.style.setProperty("--bell-left", `${r.left}px`), t.style.setProperty("--bell-top", `${r.top}px`)), t.parentElement !== n && (e && t.querySelector("[data-inbox-close]")?.click(), n.append(t), t.toggleAttribute("data-placed", e !== null));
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
		for (let t of h) this.dock(t)?.toggleAttribute("data-hot", t === e);
	}
	sideAt(e) {
		return h.find((t) => {
			let n = this.dock(t)?.getBoundingClientRect();
			return n && n.width > 0 && e.clientX >= n.left - M && e.clientX <= n.right + M && e.clientY >= n.top - M && e.clientY <= n.bottom + M;
		}) ?? null;
	}
	indexAt(e, t, n) {
		let r = e === "top" || e === "bottom", i = [...this.dock(e)?.querySelectorAll("[data-dock-item]") ?? []].filter((e) => e.dataset.dockItem !== t), a = i.findIndex((e) => {
			let t = e.getBoundingClientRect();
			return t.width > 0 && (r ? n.clientX < t.left + t.width / 2 : n.clientY < t.top + t.height / 2);
		});
		return a < 0 ? i.length : a;
	}
}, N = 5, ce = 220;
function le() {
	return document.activeElement?.closest("input, textarea, select, [contenteditable]") != null;
}
var ue = class {
	wheelTimer = 0;
	wheelOwner = null;
	constructor(e, t, n) {
		this.desk = e, this.world = t, this.gmDesk = n;
	}
	listen() {
		this.desk.addEventListener("wheel", (e) => this.onWheel(e), {
			passive: !1,
			capture: !0
		}), this.desk.addEventListener("pointerdown", (e) => this.onPointerDown(e), !0), this.desk.addEventListener("auxclick", (e) => e.button === 1 && e.preventDefault()), document.addEventListener("pointerdown", (e) => this.onDockPointerDown(e)), window.addEventListener("keydown", (e) => this.onKeyDown(e), !0), window.addEventListener("keyup", (e) => e.code === "Space" && this.releaseHand()), window.addEventListener("blur", () => this.releaseHand());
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
		if (!this.gmDesk.wide.matches || e.target.closest("dialog, [popover]") || (this.wheelOwner ??= this.ownerOf(e), window.clearTimeout(this.wheelTimer), this.wheelTimer = window.setTimeout(() => this.wheelOwner = null, ce), this.wheelOwner === "module")) return;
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
		j((e) => {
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
		j((c) => {
			if (!s && Math.hypot(c.clientX - e.clientX, c.clientY - e.clientY) < N) return;
			let l = this.gmDesk.camera.onDesk(c), [u, d] = [(l.x - o.x) / 44, (l.y - o.y) / 44];
			i.setAttribute("data-moving", ""), this.gmDesk.glide(), n || this.gmDesk.edges.offer(c), a.hidden = !1;
			let f = n ? {
				...r,
				w: Math.max(3, r.w + u),
				h: Math.max(3, r.h + d)
			} : {
				...r,
				x: r.x + u,
				y: r.y + d
			};
			s = n ? x(this.gmDesk.modules, t, {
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
			if (this.gmDesk.edges.withdraw(), r) {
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
		let n = this.world.querySelector("[data-desk-ghost]");
		if (!n) return;
		let { width: r, height: i } = this.gmDesk.sizeOf(t), a = !1, o = null, s = {
			x: 0,
			y: 0
		};
		j((c) => {
			if (!a && Math.hypot(c.clientX - e.clientX, c.clientY - e.clientY) < N) return;
			a = !0, o = this.gmDesk.edges.offer(c);
			let l = this.gmDesk.camera.onDesk(c), u = {
				id: t,
				w: r / 44,
				h: i / 44,
				x: Math.round(l.x / 44 - 1),
				y: Math.round(l.y / 44)
			};
			s = b(u, this.gmDesk.modules), n.hidden = o !== null, this.gmDesk.put(n, {
				...u,
				...s
			});
		}, (e) => {
			if (this.gmDesk.edges.withdraw(), n.hidden = !0, !a) return;
			let r = (e) => e.stopImmediatePropagation();
			window.addEventListener("click", r, {
				capture: !0,
				once: !0
			}), window.setTimeout(() => window.removeEventListener("click", r, !0)), e.type !== "pointercancel" && (o ? this.gmDesk.dropOn(o, t, e) : this.gmDesk.place(t, s));
		});
	}
	movedTo(e) {
		let t = this.gmDesk.modules.filter((t) => t.id !== e.id), n = b({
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
		if (!this.gmDesk.wide.matches || le() || document.querySelector("dialog[open], :popover-open")) return;
		if (e.key.toLowerCase() === "z" && (e.ctrlKey || e.metaKey) && !e.shiftKey) {
			if (!this.gmDesk.canUndo) return;
			e.preventDefault(), this.gmDesk.undo();
			return;
		}
		if (e.key === "Escape" && this.gmDesk.opened) {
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
			this.gmDesk.rearrange(x(this.gmDesk.modules, t, {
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
		this.gmDesk.rearrange(ie(this.gmDesk.modules, i, n), `${this.gmDesk.subjectOf(t)} mudou de lugar`), this.gmDesk.camera.bringHeadIn(this.gmDesk.find(t) ?? i);
	}
}, P = "t20:gm-desk", de = "(min-width: 64rem)", F = 220, I = 260, L = 6e3, R = 40;
function z(e = window.localStorage) {
	let t = document.querySelector("[data-desk]"), n = t?.querySelector("[data-desk-world]"), r = t?.querySelector("[data-desk-drawer]");
	t && n && r && new B(t, n, r, e).start();
}
var B = class {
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
	wide = window.matchMedia(de);
	constructor(e, t, n, r) {
		this.desk = e, this.world = t, this.drawer = n, this.storage = r, this.camera = new oe(e, t, {
			modules: () => this.modules,
			moved: () => this.saveSoon()
		}), this.edges = new se(n), this.docks = this.edges.read();
	}
	start() {
		let e = O(this.storage.getItem(P), this.docks), t = [...this.world.querySelectorAll("[data-module-on-desk]")].map((e) => ({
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
		}), this.camera.at = e?.camera ?? this.camera.at, new ResizeObserver(() => this.fitToView()).observe(this.desk), this.wide.addEventListener("change", () => this.fitToView()), new ue(this.desk, this.world, this).listen(), document.addEventListener("click", (e) => this.onClick(e), !0), window.addEventListener("pagehide", () => this.saveTimer && this.save()), this.fitToView();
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
		this.wide.matches && !this.arranged && this.camera.view.height > 0 && (this.modules = ne(this.camera.view, this.modules.map((e) => e.id))), this.draw();
	}
	boxOf(e) {
		return this.desk.querySelector(`[data-module="${e}"]`);
	}
	find(e) {
		return this.modules.find((t) => t.id === e);
	}
	draw() {
		if (this.wide.matches || (this.opened = null), this.edges.seat(this.docks, new Set(this.modules.map((e) => e.id)), this.opened), this.seatModules(), this.edges.seatInbox(this.wide.matches && this.find("inbox") ? this.boxOf("inbox") : null), !(!this.wide.matches || this.camera.view.height === 0)) {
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
		this.arranged && (window.clearTimeout(this.saveTimer), this.saveTimer = window.setTimeout(() => this.save(), F));
	}
	save() {
		window.clearTimeout(this.saveTimer), this.saveTimer = 0, this.storage.setItem(P, JSON.stringify(this.arrangement));
	}
	rearrange(e, t) {
		this.change({
			modules: e,
			arranged: !0
		}, t);
	}
	change(e, t) {
		this.past = [...this.past, this.arrangement].slice(-R), this.look({
			...this.arrangement,
			...e
		}), this.glide(), this.fitToView(), this.save(), this.offerUndo(t);
	}
	glide() {
		this.world.setAttribute("data-gliding", ""), window.clearTimeout(this.glideTimer), this.glideTimer = window.setTimeout(() => this.world.removeAttribute("data-gliding"), I);
	}
	offerUndo(e) {
		let t = this.desk.querySelector("[data-desk-toast]");
		if (!t) return;
		let n = t.querySelector("span");
		n && (n.textContent = e), t.hidden = !1, window.clearTimeout(this.undoTimer), this.undoTimer = window.setTimeout(() => t.hidden = !0, L);
	}
	get canUndo() {
		return this.past.length > 0;
	}
	undo() {
		let e = this.past.pop();
		if (!e) return;
		this.look(e), this.opened = null, this.glide(), this.fitToView(), this.save(), this.camera.flyTo(e.camera);
		let t = this.desk.querySelector("[data-desk-toast]");
		t && (t.hidden = !0);
	}
	subjectOf(e) {
		return this.boxOf(e)?.dataset.moduleSubject ?? "";
	}
	place(e, t) {
		this.opened === e && (this.opened = null), this.find(e) || this.change(this.withModule(e, t), `${this.subjectOf(e)} foi para a mesa`);
		let n = this.find(e);
		t && n ? this.camera.bringHeadIn(n) : this.arranged ? this.reveal(e) : this.camera.flyTo({
			x: 0,
			y: 0,
			z: 1
		});
	}
	withModule(e, t) {
		let { width: n, height: r } = this.sizeOf(e), [i, a] = [n / 44, r / 44], o = D(this.camera.at, this.camera.view), s = {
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
				...b(s, this.modules)
			}],
			arranged: this.arranged || !c
		};
	}
	dock(e, t = this.docks) {
		let n = this.find(e) !== void 0, r = t === this.docks || e !== "inbox";
		this.opened === e && (this.opened = null), this.change({
			docks: t,
			modules: r ? this.modules.filter((t) => t.id !== e) : this.modules
		}, `${this.subjectOf(e)} ${n && r ? "saiu da mesa" : "mudou de borda"}`);
	}
	dropOn(e, t, n) {
		this.dock(t, w(this.docks, t, e, this.edges.indexAt(e, t, n)));
	}
	open(e) {
		let t = this.opened;
		this.opened = e === t ? null : e, this.draw(), this.opened ? this.boxOf(this.opened)?.querySelector("[data-desk-do=\"close\"]")?.focus({ preventScroll: !0 }) : t && this.edges.item(t)?.querySelector("button")?.focus({ preventScroll: !0 });
	}
	reveal(e) {
		let [t, n] = [this.find(e), this.boxOf(e)];
		!t || !n || (this.camera.flyTo(T(t, this.camera.view)), n.setAttribute("data-flash", ""), window.setTimeout(() => n.removeAttribute("data-flash"), A));
	}
	onClick(e) {
		let t = e.target;
		if (!this.wide.matches) return;
		if (t.closest("[aria-controls=\"gm-inbox\"]") && this.find("inbox")) {
			e.preventDefault(), e.stopPropagation(), this.reveal("inbox");
			return;
		}
		let n = t.closest("[data-desk-do]"), [r, i] = [n?.dataset.deskDo, n?.dataset.deskModule];
		if (r === "in" && this.camera.zoom(1.2), r === "out" && this.camera.zoom(1 / 1.2), r === "reset" && this.camera.zoomBack(), r === "all" && this.modules.length > 0 && this.camera.flyTo(T(C(this.modules), this.camera.view)), r === "undo" && this.undo(), r === "place" && i && this.place(i), r === "remove" && i && this.dock(i), r === "dock" && i) {
			let e = n?.dataset.dockTo;
			this.dock(i, w(this.docks, i, e, this.docks[e].length));
		}
		r === "open" && i && this.open(i), r === "close" && this.open(null);
	}
}, V = 8e3, H = 250, fe = 1500;
function U(e) {
	return e.querySelector(":scope > section")?.getAttribute("data-request-key") ?? "";
}
function pe(e, t) {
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
function me(e) {
	e.setAttribute("data-flash", ""), window.setTimeout(() => e.removeAttribute("data-flash"), fe);
}
function he(e) {
	let t = document.querySelector("[data-inbox-said]"), n = e.querySelector(":scope > section")?.getAttribute("aria-label");
	t && n && (t.textContent = `Novo pedido: ${n}`);
}
function ge() {
	let e = /* @__PURE__ */ new Map(), t = /* @__PURE__ */ new Map(), n = () => {
		if (!document.hidden) {
			for (let [e, n] of t) {
				if (!e.isConnected || !e.hasAttribute("data-fresh")) {
					t.delete(e);
					continue;
				}
				e.hasAttribute("data-expanded") || e.matches(":hover, :focus-within") || (t.set(e, n + H), n + H >= V && q(e));
			}
			t.size === 0 && i();
		}
	}, r = 0, i = () => {
		window.clearInterval(r), r = 0;
	}, a = (e) => {
		if (he(e), G()) {
			K(e, !0), me(e);
			return;
		}
		e.style.setProperty("--notice-ms", `${V}ms`), e.setAttribute("data-fresh", ""), t.set(e, 0), r ||= window.setInterval(n, H);
	}, o = (t) => {
		for (let n of W()) {
			let r = n.dataset.request ?? "", i = U(n);
			!t && pe(e.get(r), i) && a(n), n.querySelector(":scope > section[hidden]") && q(n), e.set(r, i);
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
function X(e) {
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
function _e(e) {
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
function Z(e) {
	if (!e) return null;
	let t = /--col:\s*(-?\d+)/.exec(e), n = /--lin:\s*(-?\d+)/.exec(e);
	return !t || !n ? null : {
		col: Number(t[1]),
		lin: Number(n[1])
	};
}
function ve(e, t, n, r) {
	if (!J(e)) return;
	let i = (t.col - n.col) * r, a = (t.lin - n.lin) * r;
	i === 0 && a === 0 || e.animate([{ transform: `translate(${i}px, ${a}px)` }, { transform: "translate(0, 0)" }], {
		duration: 200,
		easing: "cubic-bezier(0.22, 1, 0.36, 1)"
	});
}
//#endregion
//#region serve/web/assets/src/table.ts
var ye = "(prefers-reduced-motion: reduce)";
function be(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "style") continue;
			let t = e.target;
			if (!t.classList?.contains("board-token") || t.classList.contains("board-token-ghost")) continue;
			let n = Z(e.oldValue), r = Z(t.getAttribute("style"));
			if (!n || !r) continue;
			let i = Number.parseFloat(getComputedStyle(t).getPropertyValue("--quadrado"));
			!Number.isFinite(i) || i <= 0 || ve(t, n, r, i);
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeOldValue: !0,
		attributeFilter: ["style"]
	});
}
function xe(e) {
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
function Se(e) {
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
function Ce(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "aria-current") continue;
			let t = e.target;
			t.getAttribute("aria-current") === "true" && X(t);
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeFilter: ["aria-current"]
	});
}
function we(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) for (let t of e.addedNodes) {
			if (t.nodeType !== Node.ELEMENT_NODE) continue;
			let e = t, n = e.matches("[data-condicao]") ? [e] : [...e.querySelectorAll("[data-condicao]")];
			for (let e of n) _e(e);
		}
	}).observe(document.body, {
		subtree: !0,
		childList: !0
	});
}
var $ = window.matchMedia(ye);
be($), xe($), Se($), Ce($), we($), m(), ge(), z();
//#endregion
