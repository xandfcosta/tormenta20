//#region serve/web/assets/src/lib/control-truth.ts
function e(e) {
	e.addEventListener("datastar-fetch", (e) => {
		let { type: r, el: i } = e.detail;
		r !== "finished" || !(i instanceof Element) || n(i) || (i instanceof HTMLInputElement && i.type === "checkbox" && (i.checked = i.defaultChecked), i instanceof HTMLSelectElement && t(i));
	});
}
function t(e) {
	let t = [...e.options].find((e) => e.defaultSelected);
	t && (e.value = t.value);
}
function n(e) {
	return e.getAttributeNames().some((e) => e.startsWith("data-bind") || e === "data-effect");
}
//#endregion
//#region serve/web/assets/src/lib/copy-text.ts
async function r(e) {
	if (navigator.clipboard) try {
		return await navigator.clipboard.writeText(e), !0;
	} catch {}
	return i(e);
}
function i(e) {
	let t = document.activeElement, n = document.createElement("textarea");
	n.value = e, n.readOnly = !0, n.style.cssText = "position:fixed;top:0;left:0;opacity:0", (document.querySelector("dialog[open]") ?? document.body).append(n), n.select(), n.setSelectionRange(0, e.length);
	let r = !1;
	try {
		r = document.execCommand("copy");
	} catch {
		r = !1;
	}
	return n.remove(), t?.focus(), r;
}
//#endregion
//#region serve/web/assets/src/lib/fetch-busy.ts
var a = "button, a, input, select, textarea, [role=\"switch\"]";
function o(e) {
	let t = /* @__PURE__ */ new WeakMap();
	e.addEventListener("datastar-fetch", (e) => {
		let { type: n, el: r } = e.detail;
		if (!(r instanceof Element) || !r.matches(a)) return;
		let i = t.get(r) ?? 0;
		if (n === "started") {
			t.set(r, i + 1), r.setAttribute("aria-busy", "true");
			return;
		}
		if (n !== "finished") return;
		let o = Math.max(0, i - 1);
		t.set(r, o), o === 0 && r.removeAttribute("aria-busy");
	});
}
//#endregion
//#region serve/web/assets/src/lib/spatial-nav.ts
var s = 2, c = {
	left: !0,
	right: !0,
	up: !1,
	down: !1
};
function l(e) {
	return (e.left + e.right) / 2;
}
function u(e) {
	return (e.top + e.bottom) / 2;
}
function ee(e, t) {
	return t === "grid" ? !0 : t === "row" ? c[e] : !c[e];
}
function d(e, t, n) {
	switch (n) {
		case "right": return l(t) > l(e) + .5;
		case "left": return l(t) < l(e) - .5;
		case "down": return u(t) > u(e) + .5;
		case "up": return u(t) < u(e) - .5;
	}
}
function f(e, t, n) {
	let r = Math.abs(l(t) - l(e)), i = Math.abs(u(t) - u(e));
	return (c[n] ? r : i) + s * (c[n] ? i : r);
}
function p(e, t, n, r) {
	if (!ee(n, r)) return null;
	let i = e.find((e) => e.id === t);
	if (!i) return null;
	let a = null, o = Infinity;
	for (let r of e) {
		if (r.id === t || !d(i.rect, r.rect, n)) continue;
		let e = f(i.rect, r.rect, n);
		e < o && (o = e, a = r.id);
	}
	return a;
}
function te(e, t, n) {
	let r = null, i = Infinity;
	for (let a of e) {
		if (!d(t, a.rect, n)) continue;
		let e = f(t, a.rect, n);
		e < i && (i = e, r = a.id);
	}
	return r;
}
function ne(e, t) {
	let n = null, r = Infinity;
	for (let i of e) {
		let e = l(i.rect) - l(t), a = u(i.rect) - u(t), o = e * e + a * a;
		o < r && (r = o, n = i.id);
	}
	return n;
}
//#endregion
//#region serve/web/assets/src/lib/scene-nav.ts
var m = "(min-width: 1280px) and (pointer: fine)", h = "a[href], button:not([disabled]), [tabindex]:not([tabindex=\"-1\"]), [data-nav-item]";
function g(e) {
	let t = /* @__PURE__ */ new WeakMap(), n = (n) => _(n, e, t), r = typeof window.matchMedia == "function" ? window.matchMedia(m) : null, i = !1, a = () => {
		let t = (r?.matches ?? !1) && e.active?.() !== !1;
		t !== i && (i = t, t ? window.addEventListener("keydown", n, !0) : window.removeEventListener("keydown", n, !0));
	};
	return a(), r?.addEventListener("change", a), () => {
		r?.removeEventListener("change", a), i && window.removeEventListener("keydown", n, !0), i = !1;
	};
}
function _(e, t, n) {
	if (e.ctrlKey || e.metaKey || e.altKey || P()) return;
	let r = t.root();
	if (!r) return;
	let i = document.activeElement?.closest("[data-nav-region]") ?? null;
	if (t.delegated || i?.dataset.navMode === "delegated") {
		if (t.onKey?.(e) || N()) return;
		let n = F(e);
		if (!n) return;
		if (t.onCommand?.(n)) {
			I(e);
			return;
		}
		n.type === "back" && (I(e), t.onEscape());
		return;
	}
	if (N()) return;
	let a = F(e);
	a && v(e, a, t, i, r, n);
}
function v(e, t, n, r, i, a) {
	switch (t.type) {
		case "back":
			x(e, n, r, i, a);
			return;
		case "bumper":
			S(e, n, t.dir);
			return;
		case "edge":
			b(e, n, r, t.to, a);
			return;
		case "move":
			y(e, n, r, t.dir, i, a);
			return;
		case "activate": return;
	}
}
function y(e, t, n, r, i, a) {
	if (!n) {
		let n = document.activeElement;
		(!n || n === document.body) && C(e, t, i, a);
		return;
	}
	let o = O(n), s = document.activeElement, c = o.indexOf(s), l = c === -1 ? null : p(k(o), String(c), r, A(n));
	if (l !== null) {
		E(o[Number(l)], n, t, a, "hover"), I(e);
		return;
	}
	let u = T(n, r, j(s), i);
	u && (w(u, j(s), t, a, "select"), I(e));
}
function b(e, t, n, r, i) {
	if (!n) return;
	let a = O(n);
	a.length !== 0 && (E(r === "first" ? a[0] : a[a.length - 1], n, t, i, "hover"), I(e));
}
function x(e, t, n, r, i) {
	I(e);
	let a = r.querySelector("[data-nav-region=\"rail\"]");
	if (n && a && n !== a) {
		w(a, j(n), t, i, "back");
		return;
	}
	t.onEscape();
}
function S(e, t, n) {
	t.bumpers && (I(e), n === "next" ? t.bumpers.next() : t.bumpers.prev(), t.sfx("select"), requestAnimationFrame(() => {
		(t.root()?.querySelector("[data-nav-region=\"rail\"]"))?.querySelector(D)?.focus();
	}));
}
function C(e, t, n, r) {
	let i = n.querySelector("[data-nav-region=\"rail\"]") ?? n.querySelector("[data-nav-region]");
	i && (w(i, re, t, r, "select"), I(e));
}
function w(e, t, n, r, i) {
	let a = r.get(e);
	if (a && e.contains(a) && M(a)) {
		E(a, e, n, r, i);
		return;
	}
	let o = e.querySelector(D);
	if (o) {
		E(o, e, n, r, i);
		return;
	}
	let s = O(e);
	if (s.length === 0) return;
	let c = ne(k(s), t);
	c !== null && E(s[Number(c)], e, n, r, i);
}
function T(e, t, n, r) {
	let i = Array.from(r.querySelectorAll("[data-nav-region]")).filter((t) => t !== e && M(t)), a = e.getAttribute(`data-nav-edge-${t}`);
	if (a) return i.find((e) => e.dataset.navRegion === a) ?? null;
	let o = te(i.map((e, t) => ({
		id: String(t),
		rect: j(e)
	})), n, t);
	return o === null ? null : i[Number(o)];
}
function E(e, t, n, r, i) {
	e.focus(), r.set(t, e), n.sfx(i), e.scrollIntoView({
		block: "nearest",
		inline: "nearest"
	});
}
var re = {
	left: 0,
	top: 0,
	right: 0,
	bottom: 0
}, D = "[role=\"tab\"][data-selected], [role=\"tab\"][data-state=\"active\"]";
function O(e) {
	return Array.from(e.querySelectorAll(h)).filter((t) => t.closest("[data-nav-region]") === e && t.getAttribute("role") !== "tabpanel" && !t.hasAttribute("data-nav-skip") && M(t));
}
function k(e) {
	return e.map((e, t) => ({
		id: String(t),
		rect: j(e)
	}));
}
function A(e) {
	let t = e.dataset.navLayout;
	return t === "grid" || t === "row" ? t : "column";
}
function j(e) {
	let t = e.getBoundingClientRect();
	return {
		left: t.left,
		top: t.top,
		right: t.right,
		bottom: t.bottom
	};
}
function M(e) {
	let t = e.getBoundingClientRect();
	return t.width > 0 && t.height > 0 && e.checkVisibility();
}
function N() {
	let e = document.activeElement;
	return e instanceof HTMLElement ? e.tagName === "INPUT" || e.tagName === "TEXTAREA" || e.tagName === "SELECT" || e.isContentEditable : !1;
}
function P() {
	return !!document.querySelector([
		"[role=\"dialog\"][data-expanded]:not([data-nav-inline])",
		"[role=\"menu\"][data-expanded]",
		"[role=\"listbox\"][data-expanded]",
		"[popover]:popover-open",
		"dialog[open]"
	].join(", "));
}
function F(e) {
	switch (e.key) {
		case "ArrowUp": return {
			type: "move",
			dir: "up"
		};
		case "ArrowDown": return {
			type: "move",
			dir: "down"
		};
		case "ArrowLeft": return {
			type: "move",
			dir: "left"
		};
		case "ArrowRight": return {
			type: "move",
			dir: "right"
		};
		case "Enter": return { type: "activate" };
		case "Escape": return { type: "back" };
		case "PageUp": return {
			type: "bumper",
			dir: "prev"
		};
		case "PageDown": return {
			type: "bumper",
			dir: "next"
		};
		case "Home": return {
			type: "edge",
			to: "first"
		};
		case "End": return {
			type: "edge",
			to: "last"
		};
		default: return null;
	}
}
function I(e) {
	e.preventDefault(), e.stopPropagation();
}
//#endregion
//#region serve/web/assets/src/lib/audio-gate.ts
var L = ["pointerdown", "keydown"], R = class {
	ctx = null;
	constructor(e, t) {
		this.openContext = e;
		for (let e of L) t.addEventListener(e, () => this.arm(), { capture: !0 });
	}
	ready() {
		let e = this.ctx;
		return e && e.state === "running" ? e : null;
	}
	arm() {
		this.ctx ||= this.openContext(), this.ctx?.state === "suspended" && this.ctx.resume();
	}
}, z = {
	hover: {
		shape: "sweep",
		type: "triangle",
		from: 1300,
		to: 1100,
		dur: .05,
		gain: .03
	},
	select: {
		shape: "sweep",
		type: "sine",
		from: 520,
		to: 780,
		dur: .12,
		gain: .08
	},
	transition: {
		shape: "sweep",
		type: "sine",
		from: 620,
		to: 200,
		dur: .28,
		gain: .06
	},
	open: {
		shape: "sweep",
		type: "sine",
		from: 320,
		to: 760,
		dur: .22,
		gain: .07
	},
	back: {
		shape: "sweep",
		type: "triangle",
		from: 660,
		to: 240,
		dur: .18,
		gain: .06
	},
	turn: {
		shape: "bell",
		partials: [880, 1320],
		dur: .9,
		gain: .1
	}
};
function B(e, t, n) {
	if (n <= 0) return;
	let r = z[t];
	if (r.shape === "bell") {
		ie(e, r, n);
		return;
	}
	V(e, r, n);
}
function V(e, { type: t, from: n, to: r, dur: i, gain: a }, o) {
	let s = e.currentTime, c = e.createOscillator();
	c.type = t, c.frequency.setValueAtTime(n, s), c.frequency.exponentialRampToValueAtTime(r, s + i), c.connect(H(e, a * o, s, .012, i)).connect(e.destination), c.start(s), c.stop(s + i + .02);
}
function ie(e, { partials: t, dur: n, gain: r }, i) {
	let a = e.currentTime;
	t.forEach((t, o) => {
		let s = r * i * (o === 0 ? 1 : .45), c = n * (o === 0 ? 1 : .55), l = e.createOscillator();
		l.type = "sine", l.frequency.setValueAtTime(t, a), l.connect(H(e, s, a, .005, c)).connect(e.destination), l.start(a), l.stop(a + c + .02);
	});
}
function H(e, t, n, r, i) {
	let a = e.createGain();
	return a.gain.setValueAtTime(1e-4, n), a.gain.exponentialRampToValueAtTime(Math.max(t, 2e-4), n + r), a.gain.exponentialRampToValueAtTime(1e-4, n + i), a;
}
//#endregion
//#region serve/web/assets/src/lib/sfx-player.ts
var U = class {
	constructor(e = W()) {
		this.gate = e;
	}
	play(e, t) {
		try {
			let n = this.gate.ready();
			n && B(n, e, t);
		} catch {}
	}
};
function W() {
	return new R(G, window);
}
function G() {
	let e = window.AudioContext ?? window.webkitAudioContext;
	return e ? new e() : null;
}
function K() {
	return new U();
}
//#endregion
//#region serve/web/assets/src/lib/ui-store.ts
var q = "t20-ui";
function J(e, t = globalThis.localStorage) {
	t?.setItem(q, JSON.stringify({ state: e }));
}
var Y = 100;
function X(e) {
	if (e) try {
		return JSON.parse(e).state;
	} catch {
		return;
	}
}
function ae(e) {
	return X(e)?.sfx === !0;
}
function oe(e) {
	return se(X(e)?.volume);
}
function se(e) {
	return typeof e != "number" || Number.isNaN(e) ? Y : Math.min(100, Math.max(0, Math.round(e)));
}
//#endregion
//#region serve/web/assets/src/scene.ts
function ce() {
	let e = globalThis.localStorage?.getItem("t20-ui") ?? null;
	return {
		som: ae(e),
		volume: oe(e)
	};
}
var Z = ce(), le = K();
function Q(e) {
	Z.som && (e === "hover" && window.matchMedia?.("(pointer: coarse)").matches || le.play(e, Z.volume / 100));
}
function ue(e) {
	if (e.hasAttribute("data-sheet")) return;
	let t = document.querySelector(`[popovertarget="${e.id}"]`);
	if (!t) return;
	let n = t.getBoundingClientRect(), r = n.top - 16, i = window.innerHeight - n.bottom - 16, a = r > i;
	e.style.top = a ? "auto" : `${Math.round(n.bottom + 8)}px`, e.style.bottom = a ? `${Math.round(window.innerHeight - n.top + 8)}px` : "auto", e.style.maxHeight = `${Math.max(96, Math.round(a ? r : i))}px`;
	let o = e.offsetWidth || 224;
	e.style.left = `${Math.round(Math.max(8, Math.min(n.left, window.innerWidth - o - 8)))}px`;
}
window.cena = {
	som() {
		return Z.som = !Z.som, J({
			sfx: Z.som,
			volume: Z.volume
		}), Z.som && Q("select"), Z.som;
	},
	volume(e) {
		return Z.volume = Math.min(100, Math.max(0, Math.round(e))), J({
			sfx: Z.som,
			volume: Z.volume
		}), Z.volume;
	},
	telaCheia() {
		return document.fullscreenElement ? (document.exitFullscreen(), !1) : (document.documentElement.requestFullscreen?.(), !0);
	},
	temTelaCheia() {
		return typeof document.documentElement.requestFullscreen == "function";
	},
	preferencias() {
		return { ...Z };
	},
	cue: Q,
	copyText: r
}, o(document), e(document);
var $ = () => document.querySelector("[data-slot=\"scene-shell\"]");
g({
	root: $,
	onEscape: () => {
		let e = $()?.dataset.voltar;
		e && (window.location.href = e);
	},
	sfx: Q
}), document.addEventListener("pointerover", (e) => {
	e.target?.closest?.("[data-cue-hover]") && Q("hover");
}, !0), document.addEventListener("click", (e) => {
	e.target?.closest?.("[data-cue-select]") && Q("select");
});
for (let e of ["beforetoggle", "toggle"]) document.addEventListener(e, (e) => {
	let t = e.target;
	t?.matches?.("[popover]") && e.newState === "open" && ue(t);
}, !0);
//#endregion
