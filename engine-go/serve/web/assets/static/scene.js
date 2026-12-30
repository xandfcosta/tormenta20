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
//#region serve/web/assets/src/lib/picture-crop.ts
var s = 512;
function c(e, t, n) {
	let r = Math.min(e, t) / n.zoom, i = (e, t) => Math.min(t - r, Math.max(0, e * t - r / 2));
	return {
		left: i(n.x, e),
		top: i(n.y, t),
		side: r
	};
}
function l(e, t) {
	if (![
		"image/jpeg",
		"image/png",
		"image/webp"
	].includes(e.type)) return `“${e.name}” não é uma imagem que sirva: envie JPG, PNG ou WebP.`;
	if (e.size > t * 1024 * 1024) {
		let n = (e.size / 1024 / 1024).toLocaleString("pt-BR", { maximumFractionDigits: 1 });
		return `“${e.name}” tem ${n} MB, e o limite são ${t} MB.`;
	}
	return null;
}
var u = null, d = {
	x: .5,
	y: .5,
	zoom: 1
}, f = (e) => document.querySelector(`[data-picture-${e}]`);
function p(e) {
	let t = e.getContext("2d");
	if (t?.clearRect(0, 0, e.width, e.height), !t || !u) return;
	let { left: n, top: r, side: i } = c(u.naturalWidth, u.naturalHeight, d);
	t.imageSmoothingQuality = "high", t.drawImage(u, n, r, i, i, 0, 0, e.width, e.height);
}
function m() {
	for (let e of document.querySelectorAll("[data-picture-frame], [data-picture-preview]")) p(e);
	let e = f("keep");
	e && (e.disabled = !u);
}
function h(e) {
	let t = f("problem");
	t && (t.hidden = !e, t.textContent = e ?? "");
}
function g(e, t = "A imagem não abriu. Escolha outro arquivo.") {
	u = null, d = {
		x: .5,
		y: .5,
		zoom: 1
	};
	let n = f("zoom");
	if (n && (n.value = "1"), h(null), m(), !e) return;
	let r = new Image();
	r.onload = () => {
		u = r, m();
	}, r.onerror = () => h(t), r.src = e;
}
function _() {
	if (!u) return "";
	let e = document.createElement("canvas");
	e.width = e.height = s, p(e);
	let t = e.toDataURL("image/webp", .85);
	return t.startsWith("data:image/webp") ? t : e.toDataURL("image/jpeg", .85);
}
function v(e, t, n) {
	if (!u) return;
	let { naturalWidth: r, naturalHeight: i } = u, a = c(r, i, d), o = a.side / n.getBoundingClientRect().width;
	d = {
		...d,
		x: (a.left + a.side / 2 - e * o) / r,
		y: (a.top + a.side / 2 - t * o) / i
	}, m();
}
var y = {
	ArrowLeft: [12, 0],
	ArrowRight: [-12, 0],
	ArrowUp: [0, 12],
	ArrowDown: [0, -12]
};
function b(e) {
	let t = (e) => e.target?.closest?.("[data-picture-frame]") ?? null;
	e.addEventListener("pointerdown", (e) => t(e)?.setPointerCapture(e.pointerId)), e.addEventListener("pointermove", (e) => {
		let n = t(e);
		n?.hasPointerCapture(e.pointerId) && v(e.movementX, e.movementY, n);
	}), e.addEventListener("keydown", (e) => {
		let n = t(e), r = y[e.key];
		!n || !r || (e.preventDefault(), e.stopPropagation(), v(r[0], r[1], n));
	}, !0), e.addEventListener("input", (e) => {
		let t = e.target;
		t.matches("[data-picture-zoom]") && (d = {
			...d,
			zoom: Number(t.value)
		}, m());
	}), e.addEventListener("change", (e) => {
		let t = e.target, n = t.matches("[data-picture-file]") ? t.files?.[0] : void 0;
		if (!n) return;
		let r = l(n, Number(t.dataset.maxMb));
		if (t.value = "", r) return h(r);
		g(URL.createObjectURL(n), `“${n.name}” não abriu como imagem. Escolha outro arquivo.`);
	});
}
//#endregion
//#region serve/web/assets/src/lib/spatial-nav.ts
var x = 2, S = {
	left: !0,
	right: !0,
	up: !1,
	down: !1
};
function C(e) {
	return (e.left + e.right) / 2;
}
function w(e) {
	return (e.top + e.bottom) / 2;
}
function T(e, t) {
	return t === "grid" ? !0 : t === "row" ? S[e] : !S[e];
}
function E(e, t, n) {
	switch (n) {
		case "right": return C(t) > C(e) + .5;
		case "left": return C(t) < C(e) - .5;
		case "down": return w(t) > w(e) + .5;
		case "up": return w(t) < w(e) - .5;
	}
}
function D(e, t, n) {
	let r = Math.abs(C(t) - C(e)), i = Math.abs(w(t) - w(e));
	return (S[n] ? r : i) + x * (S[n] ? i : r);
}
function O(e, t, n, r) {
	if (!T(n, r)) return null;
	let i = e.find((e) => e.id === t);
	if (!i) return null;
	let a = null, o = Infinity;
	for (let r of e) {
		if (r.id === t || !E(i.rect, r.rect, n)) continue;
		let e = D(i.rect, r.rect, n);
		e < o && (o = e, a = r.id);
	}
	return a;
}
function k(e, t, n) {
	let r = null, i = Infinity;
	for (let a of e) {
		if (!E(t, a.rect, n)) continue;
		let e = D(t, a.rect, n);
		e < i && (i = e, r = a.id);
	}
	return r;
}
function A(e, t) {
	let n = null, r = Infinity;
	for (let i of e) {
		let e = C(i.rect) - C(t), a = w(i.rect) - w(t), o = e * e + a * a;
		o < r && (r = o, n = i.id);
	}
	return n;
}
//#endregion
//#region serve/web/assets/src/lib/scene-nav.ts
var j = "(min-width: 1280px) and (pointer: fine)", M = "a[href], button:not([disabled]), [tabindex]:not([tabindex=\"-1\"]), [data-nav-item]";
function ee(e) {
	let t = /* @__PURE__ */ new WeakMap(), n = (n) => te(n, e, t), r = typeof window.matchMedia == "function" ? window.matchMedia(j) : null, i = !1, a = () => {
		let t = (r?.matches ?? !1) && e.active?.() !== !1;
		t !== i && (i = t, t ? window.addEventListener("keydown", n, !0) : window.removeEventListener("keydown", n, !0));
	};
	return a(), r?.addEventListener("change", a), () => {
		r?.removeEventListener("change", a), i && window.removeEventListener("keydown", n, !0), i = !1;
	};
}
function te(e, t, n) {
	if (e.ctrlKey || e.metaKey || e.altKey || W()) return;
	let r = t.root();
	if (!r) return;
	let i = document.activeElement?.closest("[data-nav-region]") ?? null;
	if (t.delegated || i?.dataset.navMode === "delegated") {
		if (t.onKey?.(e) || U()) return;
		let n = G(e);
		if (!n) return;
		if (t.onCommand?.(n)) {
			K(e);
			return;
		}
		n.type === "back" && (K(e), t.onEscape());
		return;
	}
	if (U()) return;
	let a = G(e);
	a && ne(e, a, t, i, r, n);
}
function ne(e, t, n, r, i, a) {
	switch (t.type) {
		case "back":
			ae(e, n, r, i, a);
			return;
		case "bumper":
			oe(e, n, t.dir);
			return;
		case "edge":
			ie(e, n, r, t.to, a);
			return;
		case "move":
			re(e, n, r, t.dir, i, a);
			return;
		case "activate": return;
	}
}
function re(e, t, n, r, i, a) {
	if (!n) {
		let n = document.activeElement;
		(!n || n === document.body) && se(e, t, i, a);
		return;
	}
	let o = R(n), s = document.activeElement, c = o.indexOf(s), l = c === -1 ? null : O(z(o), String(c), r, B(n));
	if (l !== null) {
		F(o[Number(l)], n, t, a, "hover"), K(e);
		return;
	}
	let u = P(n, r, V(s), i);
	u && (N(u, V(s), t, a, "select"), K(e));
}
function ie(e, t, n, r, i) {
	if (!n) return;
	let a = R(n);
	a.length !== 0 && (F(r === "first" ? a[0] : a[a.length - 1], n, t, i, "hover"), K(e));
}
function ae(e, t, n, r, i) {
	K(e);
	let a = r.querySelector("[data-nav-region=\"rail\"]");
	if (n && a && n !== a) {
		N(a, V(n), t, i, "back");
		return;
	}
	t.onEscape();
}
function oe(e, t, n) {
	t.bumpers && (K(e), n === "next" ? t.bumpers.next() : t.bumpers.prev(), t.sfx("select"), requestAnimationFrame(() => {
		(t.root()?.querySelector("[data-nav-region=\"rail\"]"))?.querySelector(L)?.focus();
	}));
}
function se(e, t, n, r) {
	let i = n.querySelector("[data-nav-region=\"rail\"]") ?? n.querySelector("[data-nav-region]");
	i && (N(i, I, t, r, "select"), K(e));
}
function N(e, t, n, r, i) {
	let a = r.get(e);
	if (a && e.contains(a) && H(a)) {
		F(a, e, n, r, i);
		return;
	}
	let o = e.querySelector(L);
	if (o) {
		F(o, e, n, r, i);
		return;
	}
	let s = R(e);
	if (s.length === 0) return;
	let c = A(z(s), t);
	c !== null && F(s[Number(c)], e, n, r, i);
}
function P(e, t, n, r) {
	let i = Array.from(r.querySelectorAll("[data-nav-region]")).filter((t) => t !== e && H(t)), a = e.getAttribute(`data-nav-edge-${t}`);
	if (a) return i.find((e) => e.dataset.navRegion === a) ?? null;
	let o = k(i.map((e, t) => ({
		id: String(t),
		rect: V(e)
	})), n, t);
	return o === null ? null : i[Number(o)];
}
function F(e, t, n, r, i) {
	e.focus(), r.set(t, e), n.sfx(i), e.scrollIntoView({
		block: "nearest",
		inline: "nearest"
	});
}
var I = {
	left: 0,
	top: 0,
	right: 0,
	bottom: 0
}, L = "[role=\"tab\"][data-selected], [role=\"tab\"][data-state=\"active\"]";
function R(e) {
	return Array.from(e.querySelectorAll(M)).filter((t) => t.closest("[data-nav-region]") === e && t.getAttribute("role") !== "tabpanel" && !t.hasAttribute("data-nav-skip") && H(t));
}
function z(e) {
	return e.map((e, t) => ({
		id: String(t),
		rect: V(e)
	}));
}
function B(e) {
	let t = e.dataset.navLayout;
	return t === "grid" || t === "row" ? t : "column";
}
function V(e) {
	let t = e.getBoundingClientRect();
	return {
		left: t.left,
		top: t.top,
		right: t.right,
		bottom: t.bottom
	};
}
function H(e) {
	let t = e.getBoundingClientRect();
	return t.width > 0 && t.height > 0 && e.checkVisibility();
}
function U() {
	let e = document.activeElement;
	return e instanceof HTMLElement ? e.tagName === "INPUT" || e.tagName === "TEXTAREA" || e.tagName === "SELECT" || e.isContentEditable : !1;
}
function W() {
	return !!document.querySelector([
		"[role=\"dialog\"][data-expanded]:not([data-nav-inline])",
		"[role=\"menu\"][data-expanded]",
		"[role=\"listbox\"][data-expanded]",
		"[popover]:popover-open",
		"dialog[open]"
	].join(", "));
}
function G(e) {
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
function K(e) {
	e.preventDefault(), e.stopPropagation();
}
//#endregion
//#region serve/web/assets/src/lib/audio-gate.ts
var ce = ["pointerdown", "keydown"], le = class {
	ctx = null;
	constructor(e, t) {
		this.openContext = e;
		for (let e of ce) t.addEventListener(e, () => this.arm(), { capture: !0 });
	}
	ready() {
		let e = this.ctx;
		return e && e.state === "running" ? e : null;
	}
	arm() {
		this.ctx ||= this.openContext(), this.ctx?.state === "suspended" && this.ctx.resume();
	}
}, ue = {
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
function de(e, t, n) {
	if (n <= 0) return;
	let r = ue[t];
	if (r.shape === "bell") {
		pe(e, r, n);
		return;
	}
	fe(e, r, n);
}
function fe(e, { type: t, from: n, to: r, dur: i, gain: a }, o) {
	let s = e.currentTime, c = e.createOscillator();
	c.type = t, c.frequency.setValueAtTime(n, s), c.frequency.exponentialRampToValueAtTime(r, s + i), c.connect(q(e, a * o, s, .012, i)).connect(e.destination), c.start(s), c.stop(s + i + .02);
}
function pe(e, { partials: t, dur: n, gain: r }, i) {
	let a = e.currentTime;
	t.forEach((t, o) => {
		let s = r * i * (o === 0 ? 1 : .45), c = n * (o === 0 ? 1 : .55), l = e.createOscillator();
		l.type = "sine", l.frequency.setValueAtTime(t, a), l.connect(q(e, s, a, .005, c)).connect(e.destination), l.start(a), l.stop(a + c + .02);
	});
}
function q(e, t, n, r, i) {
	let a = e.createGain();
	return a.gain.setValueAtTime(1e-4, n), a.gain.exponentialRampToValueAtTime(Math.max(t, 2e-4), n + r), a.gain.exponentialRampToValueAtTime(1e-4, n + i), a;
}
//#endregion
//#region serve/web/assets/src/lib/sfx-player.ts
var me = class {
	constructor(e = he()) {
		this.gate = e;
	}
	play(e, t) {
		try {
			let n = this.gate.ready();
			n && de(n, e, t);
		} catch {}
	}
};
function he() {
	return new le(ge, window);
}
function ge() {
	let e = window.AudioContext ?? window.webkitAudioContext;
	return e ? new e() : null;
}
function _e() {
	return new me();
}
//#endregion
//#region serve/web/assets/src/lib/ui-store.ts
var ve = "t20-ui";
function J(e, t = globalThis.localStorage) {
	t?.setItem(ve, JSON.stringify({ state: e }));
}
var ye = 100;
function Y(e) {
	if (e) try {
		return JSON.parse(e).state;
	} catch {
		return;
	}
}
function X(e) {
	return Y(e)?.sfx === !0;
}
function be(e) {
	return xe(Y(e)?.volume);
}
function xe(e) {
	return typeof e != "number" || Number.isNaN(e) ? ye : Math.min(100, Math.max(0, Math.round(e)));
}
//#endregion
//#region serve/web/assets/src/scene.ts
function Se() {
	let e = globalThis.localStorage?.getItem("t20-ui") ?? null;
	return {
		som: X(e),
		volume: be(e)
	};
}
var Z = Se(), Ce = _e();
function Q(e) {
	Z.som && (e === "hover" && window.matchMedia?.("(pointer: coarse)").matches || Ce.play(e, Z.volume / 100));
}
function we(e) {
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
	copyText: r,
	framePicture: g,
	croppedPicture: _
}, o(document), e(document), b(document);
var $ = () => document.querySelector("[data-slot=\"scene-shell\"]");
ee({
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
	t?.matches?.("[popover]") && e.newState === "open" && we(t);
}, !0);
//#endregion
