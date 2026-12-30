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
function ee() {
	if (!u) return "";
	let e = document.createElement("canvas");
	e.width = e.height = s, p(e);
	let t = e.toDataURL("image/webp", .85);
	return t.startsWith("data:image/webp") ? t : e.toDataURL("image/jpeg", .85);
}
function _(e, t, n) {
	if (!u) return;
	let { naturalWidth: r, naturalHeight: i } = u, a = c(r, i, d), o = a.side / n.getBoundingClientRect().width;
	d = {
		...d,
		x: (a.left + a.side / 2 - e * o) / r,
		y: (a.top + a.side / 2 - t * o) / i
	}, m();
}
var te = {
	ArrowLeft: [12, 0],
	ArrowRight: [-12, 0],
	ArrowUp: [0, 12],
	ArrowDown: [0, -12]
};
function ne(e) {
	let t = (e) => e.target?.closest?.("[data-picture-frame]") ?? null;
	e.addEventListener("pointerdown", (e) => t(e)?.setPointerCapture(e.pointerId)), e.addEventListener("pointermove", (e) => {
		let n = t(e);
		n?.hasPointerCapture(e.pointerId) && _(e.movementX, e.movementY, n);
	}), e.addEventListener("keydown", (e) => {
		let n = t(e), r = te[e.key];
		!n || !r || (e.preventDefault(), e.stopPropagation(), _(r[0], r[1], n));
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
//#region serve/web/assets/src/lib/map-upload.ts
var re = 4096;
function ie(e, t) {
	let n = Math.min(1, re / Math.max(e, t));
	return {
		width: Math.max(1, Math.round(e * n)),
		height: Math.max(1, Math.round(t * n))
	};
}
var v = (e, t, n) => new Promise((r) => e.toBlob(r, t, n));
async function y(e, t) {
	for (let n of [
		.85,
		.7,
		.5
	]) {
		let r = await v(e, "image/webp", n);
		if (r?.type !== "image/webp" && (r = await v(e, "image/jpeg", n)), r && r.size <= t) return r;
	}
	return null;
}
var b = (e) => new Promise((t, n) => {
	let r = new FileReader();
	r.onload = () => t(String(r.result)), r.onerror = () => n(r.error), r.readAsDataURL(e);
});
async function x(e, t, n) {
	let r = l(e, t);
	if (r) return { note: r };
	let i = URL.createObjectURL(e);
	try {
		let t = new Image();
		t.src = i, await t.decode();
		let r = Object.assign(document.createElement("canvas"), ie(t.naturalWidth, t.naturalHeight)), a = r.getContext("2d");
		if (!a) return { note: "Este navegador não conseguiu preparar o mapa." };
		a.imageSmoothingQuality = "high", a.drawImage(t, 0, 0, r.width, r.height);
		let o = await y(r, n);
		return o ? {
			note: "Enviando o mapa…",
			name: e.name,
			picture: await b(o)
		} : { note: `“${e.name}” continua grande demais depois de reduzido. Envie um mapa menor.` };
	} catch {
		return { note: `“${e.name}” não abriu como imagem. Escolha outro arquivo.` };
	} finally {
		URL.revokeObjectURL(i);
	}
}
function S(e) {
	e.addEventListener("change", async (e) => {
		let t = e.target, n = t.matches("[data-map-file]") ? t.files?.[0] : void 0;
		if (!n) return;
		t.value = "";
		let r = (e) => t.dispatchEvent(new CustomEvent("map-read", { detail: e }));
		r({ note: "Preparando o mapa…" }), r(await x(n, Number(t.dataset.maxMb), Number(t.dataset.maxBytes)));
	});
}
//#endregion
//#region serve/web/assets/src/lib/spatial-nav.ts
var C = 2, w = {
	left: !0,
	right: !0,
	up: !1,
	down: !1
};
function T(e) {
	return (e.left + e.right) / 2;
}
function E(e) {
	return (e.top + e.bottom) / 2;
}
function ae(e, t) {
	return t === "grid" ? !0 : t === "row" ? w[e] : !w[e];
}
function D(e, t, n) {
	switch (n) {
		case "right": return T(t) > T(e) + .5;
		case "left": return T(t) < T(e) - .5;
		case "down": return E(t) > E(e) + .5;
		case "up": return E(t) < E(e) - .5;
	}
}
function O(e, t, n) {
	let r = Math.abs(T(t) - T(e)), i = Math.abs(E(t) - E(e));
	return (w[n] ? r : i) + C * (w[n] ? i : r);
}
function oe(e, t, n, r) {
	if (!ae(n, r)) return null;
	let i = e.find((e) => e.id === t);
	if (!i) return null;
	let a = null, o = Infinity;
	for (let r of e) {
		if (r.id === t || !D(i.rect, r.rect, n)) continue;
		let e = O(i.rect, r.rect, n);
		e < o && (o = e, a = r.id);
	}
	return a;
}
function se(e, t, n) {
	let r = null, i = Infinity;
	for (let a of e) {
		if (!D(t, a.rect, n)) continue;
		let e = O(t, a.rect, n);
		e < i && (i = e, r = a.id);
	}
	return r;
}
function ce(e, t) {
	let n = null, r = Infinity;
	for (let i of e) {
		let e = T(i.rect) - T(t), a = E(i.rect) - E(t), o = e * e + a * a;
		o < r && (r = o, n = i.id);
	}
	return n;
}
//#endregion
//#region serve/web/assets/src/lib/scene-nav.ts
var le = "(min-width: 1280px) and (pointer: fine)", ue = "a[href], button:not([disabled]), [tabindex]:not([tabindex=\"-1\"]), [data-nav-item]";
function de(e) {
	let t = /* @__PURE__ */ new WeakMap(), n = (n) => fe(n, e, t), r = typeof window.matchMedia == "function" ? window.matchMedia(le) : null, i = !1, a = () => {
		let t = (r?.matches ?? !1) && e.active?.() !== !1;
		t !== i && (i = t, t ? window.addEventListener("keydown", n, !0) : window.removeEventListener("keydown", n, !0));
	};
	return a(), r?.addEventListener("change", a), () => {
		r?.removeEventListener("change", a), i && window.removeEventListener("keydown", n, !0), i = !1;
	};
}
function fe(e, t, n) {
	if (e.ctrlKey || e.metaKey || e.altKey || me()) return;
	let r = t.root();
	if (!r) return;
	let i = document.activeElement?.closest("[data-nav-region]") ?? null;
	if (t.delegated || i?.dataset.navMode === "delegated") {
		if (t.onKey?.(e) || W()) return;
		let n = G(e);
		if (!n) return;
		if (t.onCommand?.(n)) {
			K(e);
			return;
		}
		n.type === "back" && (K(e), t.onEscape());
		return;
	}
	if (W()) return;
	let a = G(e);
	a && k(e, a, t, i, r, n);
}
function k(e, t, n, r, i, a) {
	switch (t.type) {
		case "back":
			M(e, n, r, i, a);
			return;
		case "bumper":
			N(e, n, t.dir);
			return;
		case "edge":
			j(e, n, r, t.to, a);
			return;
		case "move":
			A(e, n, r, t.dir, i, a);
			return;
		case "activate": return;
	}
}
function A(e, t, n, r, i, a) {
	if (!n) {
		let n = document.activeElement;
		(!n || n === document.body) && P(e, t, i, a);
		return;
	}
	let o = B(n), s = document.activeElement, c = o.indexOf(s), l = c === -1 ? null : oe(V(o), String(c), r, pe(n));
	if (l !== null) {
		L(o[Number(l)], n, t, a, "hover"), K(e);
		return;
	}
	let u = I(n, r, H(s), i);
	u && (F(u, H(s), t, a, "select"), K(e));
}
function j(e, t, n, r, i) {
	if (!n) return;
	let a = B(n);
	a.length !== 0 && (L(r === "first" ? a[0] : a[a.length - 1], n, t, i, "hover"), K(e));
}
function M(e, t, n, r, i) {
	K(e);
	let a = r.querySelector("[data-nav-region=\"rail\"]");
	if (n && a && n !== a) {
		F(a, H(n), t, i, "back");
		return;
	}
	t.onEscape();
}
function N(e, t, n) {
	t.bumpers && (K(e), n === "next" ? t.bumpers.next() : t.bumpers.prev(), t.sfx("select"), requestAnimationFrame(() => {
		(t.root()?.querySelector("[data-nav-region=\"rail\"]"))?.querySelector(z)?.focus();
	}));
}
function P(e, t, n, r) {
	let i = n.querySelector("[data-nav-region=\"rail\"]") ?? n.querySelector("[data-nav-region]");
	i && (F(i, R, t, r, "select"), K(e));
}
function F(e, t, n, r, i) {
	let a = r.get(e);
	if (a && e.contains(a) && U(a)) {
		L(a, e, n, r, i);
		return;
	}
	let o = e.querySelector(z);
	if (o) {
		L(o, e, n, r, i);
		return;
	}
	let s = B(e);
	if (s.length === 0) return;
	let c = ce(V(s), t);
	c !== null && L(s[Number(c)], e, n, r, i);
}
function I(e, t, n, r) {
	let i = Array.from(r.querySelectorAll("[data-nav-region]")).filter((t) => t !== e && U(t)), a = e.getAttribute(`data-nav-edge-${t}`);
	if (a) return i.find((e) => e.dataset.navRegion === a) ?? null;
	let o = se(i.map((e, t) => ({
		id: String(t),
		rect: H(e)
	})), n, t);
	return o === null ? null : i[Number(o)];
}
function L(e, t, n, r, i) {
	e.focus(), r.set(t, e), n.sfx(i), e.scrollIntoView({
		block: "nearest",
		inline: "nearest"
	});
}
var R = {
	left: 0,
	top: 0,
	right: 0,
	bottom: 0
}, z = "[role=\"tab\"][data-selected], [role=\"tab\"][data-state=\"active\"]";
function B(e) {
	return Array.from(e.querySelectorAll(ue)).filter((t) => t.closest("[data-nav-region]") === e && t.getAttribute("role") !== "tabpanel" && !t.hasAttribute("data-nav-skip") && U(t));
}
function V(e) {
	return e.map((e, t) => ({
		id: String(t),
		rect: H(e)
	}));
}
function pe(e) {
	let t = e.dataset.navLayout;
	return t === "grid" || t === "row" ? t : "column";
}
function H(e) {
	let t = e.getBoundingClientRect();
	return {
		left: t.left,
		top: t.top,
		right: t.right,
		bottom: t.bottom
	};
}
function U(e) {
	let t = e.getBoundingClientRect();
	return t.width > 0 && t.height > 0 && e.checkVisibility();
}
function W() {
	let e = document.activeElement;
	return e instanceof HTMLElement ? e.tagName === "INPUT" || e.tagName === "TEXTAREA" || e.tagName === "SELECT" || e.isContentEditable : !1;
}
function me() {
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
var he = ["pointerdown", "keydown"], ge = class {
	ctx = null;
	constructor(e, t) {
		this.openContext = e;
		for (let e of he) t.addEventListener(e, () => this.arm(), { capture: !0 });
	}
	ready() {
		let e = this.ctx;
		return e && e.state === "running" ? e : null;
	}
	arm() {
		this.ctx ||= this.openContext(), this.ctx?.state === "suspended" && this.ctx.resume();
	}
}, _e = {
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
function ve(e, t, n) {
	if (n <= 0) return;
	let r = _e[t];
	if (r.shape === "bell") {
		be(e, r, n);
		return;
	}
	ye(e, r, n);
}
function ye(e, { type: t, from: n, to: r, dur: i, gain: a }, o) {
	let s = e.currentTime, c = e.createOscillator();
	c.type = t, c.frequency.setValueAtTime(n, s), c.frequency.exponentialRampToValueAtTime(r, s + i), c.connect(q(e, a * o, s, .012, i)).connect(e.destination), c.start(s), c.stop(s + i + .02);
}
function be(e, { partials: t, dur: n, gain: r }, i) {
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
var xe = class {
	constructor(e = Se()) {
		this.gate = e;
	}
	play(e, t) {
		try {
			let n = this.gate.ready();
			n && ve(n, e, t);
		} catch {}
	}
};
function Se() {
	return new ge(Ce, window);
}
function Ce() {
	let e = window.AudioContext ?? window.webkitAudioContext;
	return e ? new e() : null;
}
function we() {
	return new xe();
}
//#endregion
//#region serve/web/assets/src/lib/ui-store.ts
var Te = "t20-ui";
function J(e, t = globalThis.localStorage) {
	t?.setItem(Te, JSON.stringify({ state: e }));
}
var Ee = 100;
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
function De(e) {
	return Oe(Y(e)?.volume);
}
function Oe(e) {
	return typeof e != "number" || Number.isNaN(e) ? Ee : Math.min(100, Math.max(0, Math.round(e)));
}
//#endregion
//#region serve/web/assets/src/scene.ts
function ke() {
	let e = globalThis.localStorage?.getItem("t20-ui") ?? null;
	return {
		som: X(e),
		volume: De(e)
	};
}
var Z = ke(), Ae = we();
function Q(e) {
	Z.som && (e === "hover" && window.matchMedia?.("(pointer: coarse)").matches || Ae.play(e, Z.volume / 100));
}
function je(e) {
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
	croppedPicture: ee
}, o(document), e(document), ne(document), S(document);
var $ = () => document.querySelector("[data-slot=\"scene-shell\"]");
de({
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
	t?.matches?.("[popover]") && e.newState === "open" && je(t);
}, !0);
//#endregion
