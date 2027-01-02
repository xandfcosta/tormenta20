import { a as e, i as t, n, o as r, s as i, t as a } from "./map-drop.js";
//#region serve/web/assets/src/lib/control-truth.ts
function o(e) {
	e.addEventListener("datastar-fetch", (e) => {
		let { type: t, el: n } = e.detail;
		t !== "finished" || !(n instanceof Element) || c(n) || (n instanceof HTMLInputElement && n.type === "checkbox" && (n.checked = n.defaultChecked), n instanceof HTMLSelectElement && s(n));
	});
}
function s(e) {
	let t = [...e.options].find((e) => e.defaultSelected);
	t && (e.value = t.value);
}
function c(e) {
	return e.getAttributeNames().some((e) => e.startsWith("data-bind") || e === "data-effect");
}
//#endregion
//#region serve/web/assets/src/lib/copy-text.ts
async function l(e) {
	if (navigator.clipboard) try {
		return await navigator.clipboard.writeText(e), !0;
	} catch {}
	return u(e);
}
function u(e) {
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
var ee = "button, a, input, select, textarea, [role=\"switch\"]";
function te(e) {
	let t = /* @__PURE__ */ new WeakMap();
	e.addEventListener("datastar-fetch", (e) => {
		let { type: n, el: r } = e.detail;
		if (!(r instanceof Element) || !r.matches(ee)) return;
		let i = t.get(r) ?? 0;
		if (n === "started") {
			t.set(r, i + 1), r.setAttribute("aria-busy", "true");
			return;
		}
		if (n !== "finished") return;
		let a = Math.max(0, i - 1);
		t.set(r, a), a === 0 && r.removeAttribute("aria-busy");
	});
}
//#endregion
//#region serve/web/assets/src/lib/picture-file.ts
function ne(e, t) {
	if (!e.type.startsWith("image/")) return `“${e.name}” não é uma imagem.`;
	if (e.size > t * 1024 * 1024) {
		let n = (e.size / 1024 / 1024).toLocaleString("pt-BR", { maximumFractionDigits: 1 });
		return `“${e.name}” tem ${n} MB, e o limite são ${t} MB.`;
	}
	return null;
}
async function d(e, t) {
	let n = ne(e, t);
	if (n) return {
		image: null,
		problem: n
	};
	let r = new Image();
	r.src = URL.createObjectURL(e);
	try {
		if (await r.decode(), !r.naturalWidth) throw Error("imagem sem tamanho");
		return {
			image: r,
			problem: null
		};
	} catch {
		return {
			image: null,
			problem: `“${e.name}” não abriu como imagem. Escolha outro arquivo.`
		};
	} finally {
		URL.revokeObjectURL(r.src);
	}
}
function re(e, t, n) {
	let r = Math.min(1, n / Math.max(e, t));
	return {
		width: Math.max(1, Math.round(e * r)),
		height: Math.max(1, Math.round(t * r))
	};
}
function f(e, t, n) {
	let r = e.toDataURL("image/webp", t);
	return n || r.startsWith("data:image/webp") ? r : e.toDataURL("image/jpeg", t);
}
function ie(e, t, n) {
	for (let r of [
		.85,
		.7,
		.5
	]) {
		let i = f(e, r, n);
		if (i.length * 3 / 4 <= t) return i;
	}
	return "";
}
//#endregion
//#region serve/web/assets/src/lib/doll.ts
var ae = 512, oe = 16, se = .05;
function ce(e, t, n) {
	let [r, i, a, o, s] = [
		t,
		n,
		-1,
		-1,
		0
	];
	for (let c = 0; c < n; c++) for (let n = 0; n < t; n++) e[(c * t + n) * 4 + 3] < oe || (s++, r = Math.min(r, n), a = Math.max(a, n), i = Math.min(i, c), o = c);
	if (!s) return null;
	let c = (a - r + 1) * (o - i + 1);
	return {
		left: r,
		top: i,
		width: a - r + 1,
		height: o - i + 1,
		hasBackground: 1 - s / c < se
	};
}
function p(e) {
	let { naturalWidth: t, naturalHeight: n } = e, r = {
		left: 0,
		top: 0,
		width: t,
		height: n,
		hasBackground: !0
	}, i = Object.assign(document.createElement("canvas"), re(t, n, ae)), a = i.getContext("2d", { willReadFrequently: !0 });
	if (!a) return r;
	a.drawImage(e, 0, 0, i.width, i.height);
	let o = ce(a.getImageData(0, 0, i.width, i.height).data, i.width, i.height);
	if (!o) return r;
	let s = t / i.width, c = Math.max(0, Math.floor(o.left * s)), l = Math.max(0, Math.floor(o.top * s));
	return {
		left: c,
		top: l,
		width: Math.min(t - c, Math.ceil(o.width * s)),
		height: Math.min(n - l, Math.ceil(o.height * s)),
		hasBackground: o.hasBackground
	};
}
function m(e, t, n) {
	let r = Object.assign(document.createElement("canvas"), re(t.width, t.height, n)), i = r.getContext("2d");
	return i && (i.imageSmoothingQuality = "high", i.drawImage(e, t.left, t.top, t.width, t.height, 0, 0, r.width, r.height)), r;
}
function h(e, t, n) {
	for (let n of e.querySelectorAll("[data-doll-figure]")) n.hidden = !t, t ? n.src = t : n.removeAttribute("src");
	let r = e.querySelector("[data-doll-background]");
	r && (r.hidden = !t || !n);
}
function le(e, t) {
	let n = document.getElementById(e);
	if (!n) return;
	h(n, "", !1);
	let r = new Image();
	r.onload = () => h(n, t, p(r).hasBackground), r.src = t;
}
//#endregion
//#region serve/web/assets/src/lib/picture-upload.ts
async function ue(e, t) {
	let { image: n, problem: r } = await d(e, t.maxMb);
	if (!n) return {
		note: r,
		refused: !0
	};
	let i = p(n), a = {
		...i,
		left: 0,
		top: 0,
		width: n.naturalWidth,
		height: n.naturalHeight
	}, o = ie(m(n, t.trims ? i : a, t.maxSide), t.maxBytes, !i.hasBackground);
	return o ? {
		note: `Enviando “${e.name}”…`,
		name: e.name,
		picture: o
	} : {
		note: `“${e.name}” continua grande demais depois de reduzido. Envie um menor.`,
		refused: !0
	};
}
async function g(e, t) {
	let n = (t) => e.dispatchEvent(new CustomEvent("picture-read", { detail: t })), r = {
		maxMb: Number(e.dataset.maxMb),
		maxSide: Number(e.dataset.maxSide),
		maxBytes: Number(e.dataset.maxBytes),
		trims: "uploadTrims" in e.dataset
	};
	n({
		note: "Preparando a imagem…",
		starts: !0
	});
	for (let e of t) n(await ue(e, r));
}
function de(e) {
	e.addEventListener("change", (e) => {
		let t = e.target;
		if (!t.matches("[data-upload-file]") || !t.files?.length) return;
		let n = [...t.files];
		t.value = "", g(t, n);
	});
	let t = (e) => e.dataTransfer?.types.includes("Files") ? e.target.closest("[data-upload-drop]") : null;
	e.addEventListener("dragover", (e) => {
		t(e) && e.preventDefault();
	}), e.addEventListener("drop", (e) => {
		let n = t(e)?.querySelector("[data-upload-file]");
		!n || !e.dataTransfer?.files.length || (e.preventDefault(), g(n, [...e.dataTransfer.files]));
	});
}
//#endregion
//#region serve/web/assets/src/lib/picture-crop.ts
var fe = 512, _ = 1024;
function v(e, t, n) {
	let r = Math.min(e, t) / n.zoom, i = (e, t) => Math.min(t - r, Math.max(0, e * t - r / 2));
	return {
		left: i(n.x, e),
		top: i(n.y, t),
		side: r
	};
}
var y = {
	x: .5,
	y: .5,
	zoom: 1
}, b = /* @__PURE__ */ new Map();
function x(e) {
	let t = b.get(e) ?? {
		source: null,
		solid: null,
		framing: y,
		fresh: !1,
		moved: !1
	};
	return b.set(e, t), t;
}
var S = (e) => document.querySelector(`[data-picture-crop="${e}"]`), C = (e) => e.closest("[data-picture-crop]")?.dataset.pictureCrop ?? "";
function w(e, { source: t, framing: n }) {
	let r = e.getContext("2d");
	if (r?.clearRect(0, 0, e.width, e.height), !r || !t) return;
	let { left: i, top: a, side: o } = v(t.naturalWidth, t.naturalHeight, n);
	r.imageSmoothingQuality = "high", r.drawImage(t, i, a, o, o, 0, 0, e.width, e.height);
}
function T(e) {
	let t = x(e);
	for (let n of S(e)?.querySelectorAll("[data-picture-frame], [data-picture-preview]") ?? []) w(n, t);
	let n = document.querySelector(`[data-picture-keep="${e}"]`);
	n && (n.disabled = !t.source);
}
function E(e, t) {
	let n = S(e)?.querySelector("[data-picture-problem]");
	n && (n.hidden = !t, n.textContent = t ?? "");
}
function D(e, t, n) {
	let r = S(e), i = r?.querySelector("[data-doll-figure]"), a = t && i ? p(t) : null;
	b.set(e, {
		source: t,
		solid: a,
		framing: y,
		fresh: n,
		moved: !1
	}), r && i && h(r, t && a ? f(m(t, a, _), .85, !0) : "", a?.hasBackground ?? !1);
	let o = r?.querySelector("[data-picture-zoom]");
	o && (o.value = "1"), E(e, null), T(e);
}
function pe(e, t) {
	if (D(e, null, !1), !t) return;
	let n = new Image();
	n.onload = () => D(e, n, !1), n.onerror = () => E(e, "A imagem não abriu. Escolha outro arquivo."), n.src = t;
}
function O(e) {
	let t = x(e);
	if (!t.source) return "";
	let n = document.createElement("canvas");
	return n.width = n.height = fe, w(n, t), f(n, .85, t.solid?.hasBackground === !1);
}
function me(e) {
	let { source: t, solid: n, fresh: r, moved: i } = x("piece");
	if (!t || !n || !(r || i && !e)) return "";
	if (!e) return O("piece");
	let a = Number(S("piece")?.querySelector("[data-picture-file]")?.dataset.maxBytes), o = "";
	for (let e = _; !o && e > 0; e = Math.floor(e / 2)) o = ie(m(t, n, e), a, !n.hasBackground);
	return o;
}
function k(e, t, n) {
	let r = C(n), i = x(r);
	if (!i.source) return;
	let { naturalWidth: a, naturalHeight: o } = i.source, s = v(a, o, i.framing), c = s.side / n.getBoundingClientRect().width;
	i.framing = {
		...i.framing,
		x: (s.left + s.side / 2 - e * c) / a,
		y: (s.top + s.side / 2 - t * c) / o
	}, i.moved = !0, T(r);
}
var he = {
	ArrowLeft: [12, 0],
	ArrowRight: [-12, 0],
	ArrowUp: [0, 12],
	ArrowDown: [0, -12]
};
function ge(e) {
	let t = (e) => e.target?.closest?.("[data-picture-frame]") ?? null;
	e.addEventListener("pointerdown", (e) => t(e)?.setPointerCapture(e.pointerId)), e.addEventListener("pointermove", (e) => {
		let n = t(e);
		n?.hasPointerCapture(e.pointerId) && k(e.movementX, e.movementY, n);
	}), e.addEventListener("keydown", (e) => {
		let n = t(e), r = he[e.key];
		!n || !r || (e.preventDefault(), e.stopPropagation(), k(r[0], r[1], n));
	}, !0), e.addEventListener("input", (e) => {
		let t = e.target;
		if (!t.matches("[data-picture-zoom]")) return;
		let n = C(t), r = x(n);
		r.framing = {
			...r.framing,
			zoom: Number(t.value)
		}, r.moved = !0, T(n);
	}), e.addEventListener("change", async (e) => {
		let t = e.target, n = t.matches("[data-picture-file]") ? t.files?.[0] : void 0;
		if (!n) return;
		t.value = "";
		let r = C(t), { image: i, problem: a } = await d(n, Number(t.dataset.maxMb));
		if (!i) return E(r, a);
		D(r, i, !0);
	});
}
//#endregion
//#region serve/web/assets/src/lib/library-sift.ts
var A = /* @__PURE__ */ new WeakMap(), j = /* @__PURE__ */ new WeakMap();
function _e(e, t, n) {
	A.set(e, {
		query: t,
		group: n
	});
	let r = j.get(e) ?? new MutationObserver(() => M(e));
	j.set(e, r), M(e);
}
function M(e) {
	let { query: t, group: n } = A.get(e) ?? {
		query: "",
		group: ""
	}, r = j.get(e);
	r?.disconnect();
	let i = [...e.querySelectorAll(".ds-library-grid > button")];
	for (let e of i) e.hidden = !ye(e.textContent ?? "").includes(t);
	for (let t of e.querySelectorAll("[data-library-group]")) t.hidden = !t.querySelector(".ds-library-grid > button:not([hidden])") || n !== "" && n !== t.dataset.libraryGroup;
	let a = e.querySelector("[data-library-nothing]");
	a && (a.hidden = i.length === 0 || i.some((e) => !e.closest("[hidden]"))), r?.observe(e, {
		childList: !0,
		subtree: !0,
		attributeFilter: ["hidden"]
	});
}
function ve(e, t) {
	for (let n of e.querySelectorAll("[data-library-piece]")) {
		let e = JSON.parse(n.dataset.libraryPiece ?? "{}");
		n.setAttribute("aria-pressed", String(t !== "" && e.image === t));
	}
}
function ye(e) {
	return e.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
}
//#endregion
//#region serve/web/assets/src/lib/spatial-nav.ts
var be = 2, N = {
	left: !0,
	right: !0,
	up: !1,
	down: !1
};
function P(e) {
	return (e.left + e.right) / 2;
}
function F(e) {
	return (e.top + e.bottom) / 2;
}
function xe(e, t) {
	return t === "grid" ? !0 : t === "row" ? N[e] : !N[e];
}
function I(e, t, n) {
	switch (n) {
		case "right": return P(t) > P(e) + .5;
		case "left": return P(t) < P(e) - .5;
		case "down": return F(t) > F(e) + .5;
		case "up": return F(t) < F(e) - .5;
	}
}
function L(e, t, n) {
	let r = Math.abs(P(t) - P(e)), i = Math.abs(F(t) - F(e));
	return (N[n] ? r : i) + be * (N[n] ? i : r);
}
function Se(e, t, n, r) {
	if (!xe(n, r)) return null;
	let i = e.find((e) => e.id === t);
	if (!i) return null;
	let a = null, o = Infinity;
	for (let r of e) {
		if (r.id === t || !I(i.rect, r.rect, n)) continue;
		let e = L(i.rect, r.rect, n);
		e < o && (o = e, a = r.id);
	}
	return a;
}
function Ce(e, t, n) {
	let r = null, i = Infinity;
	for (let a of e) {
		if (!I(t, a.rect, n)) continue;
		let e = L(t, a.rect, n);
		e < i && (i = e, r = a.id);
	}
	return r;
}
function we(e, t) {
	let n = null, r = Infinity;
	for (let i of e) {
		let e = P(i.rect) - P(t), a = F(i.rect) - F(t), o = e * e + a * a;
		o < r && (r = o, n = i.id);
	}
	return n;
}
//#endregion
//#region serve/web/assets/src/lib/scene-nav.ts
var Te = "(min-width: 1280px) and (pointer: fine)", Ee = "a[href], button:not([disabled]), [tabindex]:not([tabindex=\"-1\"]), [data-nav-item]";
function De(e) {
	let t = /* @__PURE__ */ new WeakMap(), n = (n) => Oe(n, e, t), r = typeof window.matchMedia == "function" ? window.matchMedia(Te) : null, i = !1, a = () => {
		let t = (r?.matches ?? !1) && e.active?.() !== !1;
		t !== i && (i = t, t ? window.addEventListener("keydown", n, !0) : window.removeEventListener("keydown", n, !0));
	};
	return a(), r?.addEventListener("change", a), () => {
		r?.removeEventListener("change", a), i && window.removeEventListener("keydown", n, !0), i = !1;
	};
}
function Oe(e, t, n) {
	if (e.ctrlKey || e.metaKey || e.altKey || Re()) return;
	let r = t.root();
	if (!r) return;
	let i = document.activeElement?.closest("[data-nav-region]") ?? null;
	if (t.delegated || i?.dataset.navMode === "delegated") {
		if (t.onKey?.(e) || G()) return;
		let n = K(e);
		if (!n) return;
		if (t.onCommand?.(n)) {
			q(e);
			return;
		}
		n.type === "back" && (q(e), t.onEscape());
		return;
	}
	if (G()) return;
	let a = K(e);
	a && ke(e, a, t, i, r, n);
}
function ke(e, t, n, r, i, a) {
	switch (t.type) {
		case "back":
			Me(e, n, r, i, a);
			return;
		case "bumper":
			Ne(e, n, t.dir);
			return;
		case "edge":
			je(e, n, r, t.to, a);
			return;
		case "move":
			Ae(e, n, r, t.dir, i, a);
			return;
		case "activate": return;
	}
}
function Ae(e, t, n, r, i, a) {
	if (!n) {
		let n = document.activeElement;
		(!n || n === document.body) && Pe(e, t, i, a);
		return;
	}
	let o = V(n), s = document.activeElement, c = o.indexOf(s), l = c === -1 ? null : Se(H(o), String(c), r, Le(n));
	if (l !== null) {
		z(o[Number(l)], n, t, a, "hover"), q(e);
		return;
	}
	let u = Fe(n, r, U(s), i);
	u && (R(u, U(s), t, a, "select"), q(e));
}
function je(e, t, n, r, i) {
	if (!n) return;
	let a = V(n);
	a.length !== 0 && (z(r === "first" ? a[0] : a[a.length - 1], n, t, i, "hover"), q(e));
}
function Me(e, t, n, r, i) {
	q(e);
	let a = r.querySelector("[data-nav-region=\"rail\"]");
	if (n && a && n !== a) {
		R(a, U(n), t, i, "back");
		return;
	}
	t.onEscape();
}
function Ne(e, t, n) {
	t.bumpers && (q(e), n === "next" ? t.bumpers.next() : t.bumpers.prev(), t.sfx("select"), requestAnimationFrame(() => {
		(t.root()?.querySelector("[data-nav-region=\"rail\"]"))?.querySelector(B)?.focus();
	}));
}
function Pe(e, t, n, r) {
	let i = n.querySelector("[data-nav-region=\"rail\"]") ?? n.querySelector("[data-nav-region]");
	i && (R(i, Ie, t, r, "select"), q(e));
}
function R(e, t, n, r, i) {
	let a = r.get(e);
	if (a && e.contains(a) && W(a)) {
		z(a, e, n, r, i);
		return;
	}
	let o = e.querySelector(B);
	if (o) {
		z(o, e, n, r, i);
		return;
	}
	let s = V(e);
	if (s.length === 0) return;
	let c = we(H(s), t);
	c !== null && z(s[Number(c)], e, n, r, i);
}
function Fe(e, t, n, r) {
	let i = Array.from(r.querySelectorAll("[data-nav-region]")).filter((t) => t !== e && W(t)), a = e.getAttribute(`data-nav-edge-${t}`);
	if (a) return i.find((e) => e.dataset.navRegion === a) ?? null;
	let o = Ce(i.map((e, t) => ({
		id: String(t),
		rect: U(e)
	})), n, t);
	return o === null ? null : i[Number(o)];
}
function z(e, t, n, r, i) {
	e.focus(), r.set(t, e), n.sfx(i), e.scrollIntoView({
		block: "nearest",
		inline: "nearest"
	});
}
var Ie = {
	left: 0,
	top: 0,
	right: 0,
	bottom: 0
}, B = "[role=\"tab\"][data-selected], [role=\"tab\"][data-state=\"active\"]";
function V(e) {
	return Array.from(e.querySelectorAll(Ee)).filter((t) => t.closest("[data-nav-region]") === e && t.getAttribute("role") !== "tabpanel" && !t.hasAttribute("data-nav-skip") && W(t));
}
function H(e) {
	return e.map((e, t) => ({
		id: String(t),
		rect: U(e)
	}));
}
function Le(e) {
	let t = e.dataset.navLayout;
	return t === "grid" || t === "row" ? t : "column";
}
function U(e) {
	let t = e.getBoundingClientRect();
	return {
		left: t.left,
		top: t.top,
		right: t.right,
		bottom: t.bottom
	};
}
function W(e) {
	let t = e.getBoundingClientRect();
	return t.width > 0 && t.height > 0 && e.checkVisibility();
}
function G() {
	let e = document.activeElement;
	return e instanceof HTMLElement ? e.tagName === "INPUT" || e.tagName === "TEXTAREA" || e.tagName === "SELECT" || e.isContentEditable : !1;
}
function Re() {
	return !!document.querySelector([
		"[role=\"dialog\"][data-expanded]:not([data-nav-inline])",
		"[role=\"menu\"][data-expanded]",
		"[role=\"listbox\"][data-expanded]",
		"[popover]:popover-open",
		"dialog[open]"
	].join(", "));
}
function K(e) {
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
function q(e) {
	e.preventDefault(), e.stopPropagation();
}
//#endregion
//#region serve/web/assets/src/lib/audio-gate.ts
var ze = ["pointerdown", "keydown"], Be = class {
	ctx = null;
	constructor(e, t) {
		this.openContext = e;
		for (let e of ze) t.addEventListener(e, () => this.arm(), { capture: !0 });
	}
	ready() {
		let e = this.ctx;
		return e && e.state === "running" ? e : null;
	}
	arm() {
		this.ctx ||= this.openContext(), this.ctx?.state === "suspended" && this.ctx.resume();
	}
}, Ve = {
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
function He(e, t, n) {
	if (n <= 0) return;
	let r = Ve[t];
	if (r.shape === "bell") {
		We(e, r, n);
		return;
	}
	Ue(e, r, n);
}
function Ue(e, { type: t, from: n, to: r, dur: i, gain: a }, o) {
	let s = e.currentTime, c = e.createOscillator();
	c.type = t, c.frequency.setValueAtTime(n, s), c.frequency.exponentialRampToValueAtTime(r, s + i), c.connect(J(e, a * o, s, .012, i)).connect(e.destination), c.start(s), c.stop(s + i + .02);
}
function We(e, { partials: t, dur: n, gain: r }, i) {
	let a = e.currentTime;
	t.forEach((t, o) => {
		let s = r * i * (o === 0 ? 1 : .45), c = n * (o === 0 ? 1 : .55), l = e.createOscillator();
		l.type = "sine", l.frequency.setValueAtTime(t, a), l.connect(J(e, s, a, .005, c)).connect(e.destination), l.start(a), l.stop(a + c + .02);
	});
}
function J(e, t, n, r, i) {
	let a = e.createGain();
	return a.gain.setValueAtTime(1e-4, n), a.gain.exponentialRampToValueAtTime(Math.max(t, 2e-4), n + r), a.gain.exponentialRampToValueAtTime(1e-4, n + i), a;
}
//#endregion
//#region serve/web/assets/src/lib/sfx-player.ts
var Ge = class {
	constructor(e = Ke()) {
		this.gate = e;
	}
	play(e, t) {
		try {
			let n = this.gate.ready();
			n && He(n, e, t);
		} catch {}
	}
};
function Ke() {
	return new Be(qe, window);
}
function qe() {
	let e = window.AudioContext ?? window.webkitAudioContext;
	return e ? new e() : null;
}
function Je() {
	return new Ge();
}
//#endregion
//#region serve/web/assets/src/lib/ui-store.ts
var Ye = "t20-ui";
function Y(e, t = globalThis.localStorage) {
	t?.setItem(Ye, JSON.stringify({ state: e }));
}
var Xe = 100;
function X(e) {
	if (e) try {
		return JSON.parse(e).state;
	} catch {
		return;
	}
}
function Ze(e) {
	return X(e)?.sfx === !0;
}
function Qe(e) {
	return $e(X(e)?.volume);
}
function $e(e) {
	return typeof e != "number" || Number.isNaN(e) ? Xe : Math.min(100, Math.max(0, Math.round(e)));
}
//#endregion
//#region serve/web/assets/src/scene.ts
function et() {
	let e = globalThis.localStorage?.getItem("t20-ui") ?? null;
	return {
		som: Ze(e),
		volume: Qe(e)
	};
}
var Z = et(), tt = Je();
function Q(e) {
	Z.som && (e === "hover" && window.matchMedia?.("(pointer: coarse)").matches || tt.play(e, Z.volume / 100));
}
function nt(e) {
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
		return Z.som = !Z.som, Y({
			sfx: Z.som,
			volume: Z.volume
		}), Z.som && Q("select"), Z.som;
	},
	volume(e) {
		return Z.volume = Math.min(100, Math.max(0, Math.round(e))), Y({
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
	copyText: l,
	framePicture: pe,
	croppedPicture: O,
	pieceToKeep: me,
	showDoll: le,
	siftLibrary: _e,
	markReadyPicture: ve,
	floorAt: e,
	takesToken: i,
	draggedBy: t,
	outOfView: r
}, te(document), o(document), ge(document), de(document), n(), a();
var $ = () => document.querySelector("[data-slot=\"scene-shell\"]");
De({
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
	t?.matches?.("[popover]") && e.newState === "open" && nt(t);
}, !0);
//#endregion
