import { n as e, t } from "./map-drop.js";
//#region serve/web/assets/src/lib/control-truth.ts
function n(e) {
	e.addEventListener("datastar-fetch", (e) => {
		let { type: t, el: n } = e.detail;
		t !== "finished" || !(n instanceof Element) || i(n) || (n instanceof HTMLInputElement && n.type === "checkbox" && (n.checked = n.defaultChecked), n instanceof HTMLSelectElement && r(n));
	});
}
function r(e) {
	let t = [...e.options].find((e) => e.defaultSelected);
	t && (e.value = t.value);
}
function i(e) {
	return e.getAttributeNames().some((e) => e.startsWith("data-bind") || e === "data-effect");
}
//#endregion
//#region serve/web/assets/src/lib/copy-text.ts
async function a(e) {
	if (navigator.clipboard) try {
		return await navigator.clipboard.writeText(e), !0;
	} catch {}
	return o(e);
}
function o(e) {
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
var s = "button, a, input, select, textarea, [role=\"switch\"]";
function c(e) {
	let t = /* @__PURE__ */ new WeakMap();
	e.addEventListener("datastar-fetch", (e) => {
		let { type: n, el: r } = e.detail;
		if (!(r instanceof Element) || !r.matches(s)) return;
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
function l(e, t) {
	if (!e.type.startsWith("image/")) return `“${e.name}” não é uma imagem.`;
	if (e.size > t * 1024 * 1024) {
		let n = (e.size / 1024 / 1024).toLocaleString("pt-BR", { maximumFractionDigits: 1 });
		return `“${e.name}” tem ${n} MB, e o limite são ${t} MB.`;
	}
	return null;
}
async function u(e, t) {
	let n = l(e, t);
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
function d(e, t, n) {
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
function p(e, t, n) {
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
var ee = 512, te = 16, ne = .05;
function re(e, t, n) {
	let [r, i, a, o, s] = [
		t,
		n,
		-1,
		-1,
		0
	];
	for (let c = 0; c < n; c++) for (let n = 0; n < t; n++) e[(c * t + n) * 4 + 3] < te || (s++, r = Math.min(r, n), a = Math.max(a, n), i = Math.min(i, c), o = c);
	if (!s) return null;
	let c = (a - r + 1) * (o - i + 1);
	return {
		left: r,
		top: i,
		width: a - r + 1,
		height: o - i + 1,
		hasBackground: 1 - s / c < ne
	};
}
function m(e) {
	let { naturalWidth: t, naturalHeight: n } = e, r = {
		left: 0,
		top: 0,
		width: t,
		height: n,
		hasBackground: !0
	}, i = Object.assign(document.createElement("canvas"), d(t, n, ee)), a = i.getContext("2d", { willReadFrequently: !0 });
	if (!a) return r;
	a.drawImage(e, 0, 0, i.width, i.height);
	let o = re(a.getImageData(0, 0, i.width, i.height).data, i.width, i.height);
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
function h(e, t, n) {
	let r = Object.assign(document.createElement("canvas"), d(t.width, t.height, n)), i = r.getContext("2d");
	return i && (i.imageSmoothingQuality = "high", i.drawImage(e, t.left, t.top, t.width, t.height, 0, 0, r.width, r.height)), r;
}
function g(e, t, n) {
	for (let n of e.querySelectorAll("[data-doll-figure]")) n.hidden = !t, t ? n.src = t : n.removeAttribute("src");
	let r = e.querySelector("[data-doll-background]");
	r && (r.hidden = !t || !n);
}
function ie(e, t) {
	let n = document.getElementById(e);
	if (!n) return;
	g(n, "", !1);
	let r = new Image();
	r.onload = () => g(n, t, m(r).hasBackground), r.src = t;
}
//#endregion
//#region serve/web/assets/src/lib/picture-upload.ts
async function ae(e, t) {
	let { image: n, problem: r } = await u(e, t.maxMb);
	if (!n) return {
		note: r,
		refused: !0
	};
	let i = m(n), a = {
		...i,
		left: 0,
		top: 0,
		width: n.naturalWidth,
		height: n.naturalHeight
	}, o = p(h(n, t.trims ? i : a, t.maxSide), t.maxBytes, !i.hasBackground);
	return o ? {
		note: `Enviando “${e.name}”…`,
		name: e.name,
		picture: o
	} : {
		note: `“${e.name}” continua grande demais depois de reduzido. Envie um menor.`,
		refused: !0
	};
}
async function _(e, t) {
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
	for (let e of t) n(await ae(e, r));
}
function oe(e) {
	e.addEventListener("change", (e) => {
		let t = e.target;
		if (!t.matches("[data-upload-file]") || !t.files?.length) return;
		let n = [...t.files];
		t.value = "", _(t, n);
	});
	let t = (e) => e.dataTransfer?.types.includes("Files") ? e.target.closest("[data-upload-drop]") : null;
	e.addEventListener("dragover", (e) => {
		t(e) && e.preventDefault();
	}), e.addEventListener("drop", (e) => {
		let n = t(e)?.querySelector("[data-upload-file]");
		!n || !e.dataTransfer?.files.length || (e.preventDefault(), _(n, [...e.dataTransfer.files]));
	});
}
//#endregion
//#region serve/web/assets/src/lib/picture-crop.ts
var se = 512, v = 1024;
function y(e, t, n) {
	let r = Math.min(e, t) / n.zoom, i = (e, t) => Math.min(t - r, Math.max(0, e * t - r / 2));
	return {
		left: i(n.x, e),
		top: i(n.y, t),
		side: r
	};
}
var b = {
	x: .5,
	y: .5,
	zoom: 1
}, x = /* @__PURE__ */ new Map();
function S(e) {
	let t = x.get(e) ?? {
		source: null,
		solid: null,
		framing: b,
		fresh: !1,
		moved: !1
	};
	return x.set(e, t), t;
}
var C = (e) => document.querySelector(`[data-picture-crop="${e}"]`), w = (e) => e.closest("[data-picture-crop]")?.dataset.pictureCrop ?? "";
function T(e, { source: t, framing: n }) {
	let r = e.getContext("2d");
	if (r?.clearRect(0, 0, e.width, e.height), !r || !t) return;
	let { left: i, top: a, side: o } = y(t.naturalWidth, t.naturalHeight, n);
	r.imageSmoothingQuality = "high", r.drawImage(t, i, a, o, o, 0, 0, e.width, e.height);
}
function E(e) {
	let t = S(e);
	for (let n of C(e)?.querySelectorAll("[data-picture-frame], [data-picture-preview]") ?? []) T(n, t);
	let n = document.querySelector(`[data-picture-keep="${e}"]`);
	n && (n.disabled = !t.source);
}
function D(e, t) {
	let n = C(e)?.querySelector("[data-picture-problem]");
	n && (n.hidden = !t, n.textContent = t ?? "");
}
function O(e, t, n) {
	let r = C(e), i = r?.querySelector("[data-doll-figure]"), a = t && i ? m(t) : null;
	x.set(e, {
		source: t,
		solid: a,
		framing: b,
		fresh: n,
		moved: !1
	}), r && i && g(r, t && a ? f(h(t, a, v), .85, !0) : "", a?.hasBackground ?? !1);
	let o = r?.querySelector("[data-picture-zoom]");
	o && (o.value = "1"), D(e, null), E(e);
}
function ce(e, t) {
	if (O(e, null, !1), !t) return;
	let n = new Image();
	n.onload = () => O(e, n, !1), n.onerror = () => D(e, "A imagem não abriu. Escolha outro arquivo."), n.src = t;
}
function k(e) {
	let t = S(e);
	if (!t.source) return "";
	let n = document.createElement("canvas");
	return n.width = n.height = se, T(n, t), f(n, .85, t.solid?.hasBackground === !1);
}
function le(e) {
	let { source: t, solid: n, fresh: r, moved: i } = S("piece");
	if (!t || !n || !(r || i && !e)) return "";
	if (!e) return k("piece");
	let a = Number(C("piece")?.querySelector("[data-picture-file]")?.dataset.maxBytes), o = "";
	for (let e = v; !o && e > 0; e = Math.floor(e / 2)) o = p(h(t, n, e), a, !n.hasBackground);
	return o;
}
function A(e, t, n) {
	let r = w(n), i = S(r);
	if (!i.source) return;
	let { naturalWidth: a, naturalHeight: o } = i.source, s = y(a, o, i.framing), c = s.side / n.getBoundingClientRect().width;
	i.framing = {
		...i.framing,
		x: (s.left + s.side / 2 - e * c) / a,
		y: (s.top + s.side / 2 - t * c) / o
	}, i.moved = !0, E(r);
}
var ue = {
	ArrowLeft: [12, 0],
	ArrowRight: [-12, 0],
	ArrowUp: [0, 12],
	ArrowDown: [0, -12]
};
function de(e) {
	let t = (e) => e.target?.closest?.("[data-picture-frame]") ?? null;
	e.addEventListener("pointerdown", (e) => t(e)?.setPointerCapture(e.pointerId)), e.addEventListener("pointermove", (e) => {
		let n = t(e);
		n?.hasPointerCapture(e.pointerId) && A(e.movementX, e.movementY, n);
	}), e.addEventListener("keydown", (e) => {
		let n = t(e), r = ue[e.key];
		!n || !r || (e.preventDefault(), e.stopPropagation(), A(r[0], r[1], n));
	}, !0), e.addEventListener("input", (e) => {
		let t = e.target;
		if (!t.matches("[data-picture-zoom]")) return;
		let n = w(t), r = S(n);
		r.framing = {
			...r.framing,
			zoom: Number(t.value)
		}, r.moved = !0, E(n);
	}), e.addEventListener("change", async (e) => {
		let t = e.target, n = t.matches("[data-picture-file]") ? t.files?.[0] : void 0;
		if (!n) return;
		t.value = "";
		let r = w(t), { image: i, problem: a } = await u(n, Number(t.dataset.maxMb));
		if (!i) return D(r, a);
		O(r, i, !0);
	});
}
//#endregion
//#region serve/web/assets/src/lib/library-sift.ts
var j = /* @__PURE__ */ new WeakMap(), M = /* @__PURE__ */ new WeakMap();
function fe(e, t, n) {
	j.set(e, {
		query: t,
		group: n
	});
	let r = M.get(e) ?? new MutationObserver(() => N(e));
	M.set(e, r), N(e);
}
function N(e) {
	let { query: t, group: n } = j.get(e) ?? {
		query: "",
		group: ""
	}, r = M.get(e);
	r?.disconnect();
	let i = [...e.querySelectorAll(".ds-library-grid > button")];
	for (let e of i) e.hidden = !me(e.textContent ?? "").includes(t);
	for (let t of e.querySelectorAll("[data-library-group]")) t.hidden = !t.querySelector(".ds-library-grid > button:not([hidden])") || n !== "" && n !== t.dataset.libraryGroup;
	let a = e.querySelector("[data-library-nothing]");
	a && (a.hidden = i.length === 0 || i.some((e) => !e.closest("[hidden]"))), r?.observe(e, {
		childList: !0,
		subtree: !0,
		attributeFilter: ["hidden"]
	});
}
function pe(e, t) {
	for (let n of e.querySelectorAll("[data-library-piece]")) {
		let e = JSON.parse(n.dataset.libraryPiece ?? "{}");
		n.setAttribute("aria-pressed", String(t !== "" && e.image === t));
	}
}
function me(e) {
	return e.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
}
//#endregion
//#region serve/web/assets/src/lib/spatial-nav.ts
var he = 2, P = {
	left: !0,
	right: !0,
	up: !1,
	down: !1
};
function F(e) {
	return (e.left + e.right) / 2;
}
function I(e) {
	return (e.top + e.bottom) / 2;
}
function ge(e, t) {
	return t === "grid" ? !0 : t === "row" ? P[e] : !P[e];
}
function L(e, t, n) {
	switch (n) {
		case "right": return F(t) > F(e) + .5;
		case "left": return F(t) < F(e) - .5;
		case "down": return I(t) > I(e) + .5;
		case "up": return I(t) < I(e) - .5;
	}
}
function R(e, t, n) {
	let r = Math.abs(F(t) - F(e)), i = Math.abs(I(t) - I(e));
	return (P[n] ? r : i) + he * (P[n] ? i : r);
}
function _e(e, t, n, r) {
	if (!ge(n, r)) return null;
	let i = e.find((e) => e.id === t);
	if (!i) return null;
	let a = null, o = Infinity;
	for (let r of e) {
		if (r.id === t || !L(i.rect, r.rect, n)) continue;
		let e = R(i.rect, r.rect, n);
		e < o && (o = e, a = r.id);
	}
	return a;
}
function ve(e, t, n) {
	let r = null, i = Infinity;
	for (let a of e) {
		if (!L(t, a.rect, n)) continue;
		let e = R(t, a.rect, n);
		e < i && (i = e, r = a.id);
	}
	return r;
}
function ye(e, t) {
	let n = null, r = Infinity;
	for (let i of e) {
		let e = F(i.rect) - F(t), a = I(i.rect) - I(t), o = e * e + a * a;
		o < r && (r = o, n = i.id);
	}
	return n;
}
//#endregion
//#region serve/web/assets/src/lib/scene-nav.ts
var be = "(min-width: 1280px) and (pointer: fine)", xe = "a[href], button:not([disabled]), [tabindex]:not([tabindex=\"-1\"]), [data-nav-item]";
function Se(e) {
	let t = /* @__PURE__ */ new WeakMap(), n = (n) => Ce(n, e, t), r = typeof window.matchMedia == "function" ? window.matchMedia(be) : null, i = !1, a = () => {
		let t = (r?.matches ?? !1) && e.active?.() !== !1;
		t !== i && (i = t, t ? window.addEventListener("keydown", n, !0) : window.removeEventListener("keydown", n, !0));
	};
	return a(), r?.addEventListener("change", a), () => {
		r?.removeEventListener("change", a), i && window.removeEventListener("keydown", n, !0), i = !1;
	};
}
function Ce(e, t, n) {
	if (e.ctrlKey || e.metaKey || e.altKey || Ne()) return;
	let r = t.root();
	if (!r) return;
	let i = document.activeElement?.closest("[data-nav-region]") ?? null;
	if (t.delegated || i?.dataset.navMode === "delegated") {
		if (t.onKey?.(e) || K()) return;
		let n = q(e);
		if (!n) return;
		if (t.onCommand?.(n)) {
			J(e);
			return;
		}
		n.type === "back" && (J(e), t.onEscape());
		return;
	}
	if (K()) return;
	let a = q(e);
	a && we(e, a, t, i, r, n);
}
function we(e, t, n, r, i, a) {
	switch (t.type) {
		case "back":
			De(e, n, r, i, a);
			return;
		case "bumper":
			Oe(e, n, t.dir);
			return;
		case "edge":
			Ee(e, n, r, t.to, a);
			return;
		case "move":
			Te(e, n, r, t.dir, i, a);
			return;
		case "activate": return;
	}
}
function Te(e, t, n, r, i, a) {
	if (!n) {
		let n = document.activeElement;
		(!n || n === document.body) && ke(e, t, i, a);
		return;
	}
	let o = H(n), s = document.activeElement, c = o.indexOf(s), l = c === -1 ? null : _e(U(o), String(c), r, Me(n));
	if (l !== null) {
		B(o[Number(l)], n, t, a, "hover"), J(e);
		return;
	}
	let u = Ae(n, r, W(s), i);
	u && (z(u, W(s), t, a, "select"), J(e));
}
function Ee(e, t, n, r, i) {
	if (!n) return;
	let a = H(n);
	a.length !== 0 && (B(r === "first" ? a[0] : a[a.length - 1], n, t, i, "hover"), J(e));
}
function De(e, t, n, r, i) {
	J(e);
	let a = r.querySelector("[data-nav-region=\"rail\"]");
	if (n && a && n !== a) {
		z(a, W(n), t, i, "back");
		return;
	}
	t.onEscape();
}
function Oe(e, t, n) {
	t.bumpers && (J(e), n === "next" ? t.bumpers.next() : t.bumpers.prev(), t.sfx("select"), requestAnimationFrame(() => {
		(t.root()?.querySelector("[data-nav-region=\"rail\"]"))?.querySelector(V)?.focus();
	}));
}
function ke(e, t, n, r) {
	let i = n.querySelector("[data-nav-region=\"rail\"]") ?? n.querySelector("[data-nav-region]");
	i && (z(i, je, t, r, "select"), J(e));
}
function z(e, t, n, r, i) {
	let a = r.get(e);
	if (a && e.contains(a) && G(a)) {
		B(a, e, n, r, i);
		return;
	}
	let o = e.querySelector(V);
	if (o) {
		B(o, e, n, r, i);
		return;
	}
	let s = H(e);
	if (s.length === 0) return;
	let c = ye(U(s), t);
	c !== null && B(s[Number(c)], e, n, r, i);
}
function Ae(e, t, n, r) {
	let i = Array.from(r.querySelectorAll("[data-nav-region]")).filter((t) => t !== e && G(t)), a = e.getAttribute(`data-nav-edge-${t}`);
	if (a) return i.find((e) => e.dataset.navRegion === a) ?? null;
	let o = ve(i.map((e, t) => ({
		id: String(t),
		rect: W(e)
	})), n, t);
	return o === null ? null : i[Number(o)];
}
function B(e, t, n, r, i) {
	e.focus(), r.set(t, e), n.sfx(i), e.scrollIntoView({
		block: "nearest",
		inline: "nearest"
	});
}
var je = {
	left: 0,
	top: 0,
	right: 0,
	bottom: 0
}, V = "[role=\"tab\"][data-selected], [role=\"tab\"][data-state=\"active\"]";
function H(e) {
	return Array.from(e.querySelectorAll(xe)).filter((t) => t.closest("[data-nav-region]") === e && t.getAttribute("role") !== "tabpanel" && !t.hasAttribute("data-nav-skip") && G(t));
}
function U(e) {
	return e.map((e, t) => ({
		id: String(t),
		rect: W(e)
	}));
}
function Me(e) {
	let t = e.dataset.navLayout;
	return t === "grid" || t === "row" ? t : "column";
}
function W(e) {
	let t = e.getBoundingClientRect();
	return {
		left: t.left,
		top: t.top,
		right: t.right,
		bottom: t.bottom
	};
}
function G(e) {
	let t = e.getBoundingClientRect();
	return t.width > 0 && t.height > 0 && e.checkVisibility();
}
function K() {
	let e = document.activeElement;
	return e instanceof HTMLElement ? e.tagName === "INPUT" || e.tagName === "TEXTAREA" || e.tagName === "SELECT" || e.isContentEditable : !1;
}
function Ne() {
	return !!document.querySelector([
		"[role=\"dialog\"][data-expanded]:not([data-nav-inline])",
		"[role=\"menu\"][data-expanded]",
		"[role=\"listbox\"][data-expanded]",
		"[popover]:popover-open",
		"dialog[open]"
	].join(", "));
}
function q(e) {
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
function J(e) {
	e.preventDefault(), e.stopPropagation();
}
//#endregion
//#region serve/web/assets/src/lib/audio-gate.ts
var Pe = ["pointerdown", "keydown"], Fe = class {
	ctx = null;
	constructor(e, t) {
		this.openContext = e;
		for (let e of Pe) t.addEventListener(e, () => this.arm(), { capture: !0 });
	}
	ready() {
		let e = this.ctx;
		return e && e.state === "running" ? e : null;
	}
	arm() {
		this.ctx ||= this.openContext(), this.ctx?.state === "suspended" && this.ctx.resume();
	}
}, Ie = {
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
function Le(e, t, n) {
	if (n <= 0) return;
	let r = Ie[t];
	if (r.shape === "bell") {
		ze(e, r, n);
		return;
	}
	Re(e, r, n);
}
function Re(e, { type: t, from: n, to: r, dur: i, gain: a }, o) {
	let s = e.currentTime, c = e.createOscillator();
	c.type = t, c.frequency.setValueAtTime(n, s), c.frequency.exponentialRampToValueAtTime(r, s + i), c.connect(Y(e, a * o, s, .012, i)).connect(e.destination), c.start(s), c.stop(s + i + .02);
}
function ze(e, { partials: t, dur: n, gain: r }, i) {
	let a = e.currentTime;
	t.forEach((t, o) => {
		let s = r * i * (o === 0 ? 1 : .45), c = n * (o === 0 ? 1 : .55), l = e.createOscillator();
		l.type = "sine", l.frequency.setValueAtTime(t, a), l.connect(Y(e, s, a, .005, c)).connect(e.destination), l.start(a), l.stop(a + c + .02);
	});
}
function Y(e, t, n, r, i) {
	let a = e.createGain();
	return a.gain.setValueAtTime(1e-4, n), a.gain.exponentialRampToValueAtTime(Math.max(t, 2e-4), n + r), a.gain.exponentialRampToValueAtTime(1e-4, n + i), a;
}
//#endregion
//#region serve/web/assets/src/lib/sfx-player.ts
var Be = class {
	constructor(e = Ve()) {
		this.gate = e;
	}
	play(e, t) {
		try {
			let n = this.gate.ready();
			n && Le(n, e, t);
		} catch {}
	}
};
function Ve() {
	return new Fe(He, window);
}
function He() {
	let e = window.AudioContext ?? window.webkitAudioContext;
	return e ? new e() : null;
}
function Ue() {
	return new Be();
}
//#endregion
//#region serve/web/assets/src/lib/ui-store.ts
var We = "t20-ui";
function X(e, t = globalThis.localStorage) {
	t?.setItem(We, JSON.stringify({ state: e }));
}
var Ge = 100;
function Z(e) {
	if (e) try {
		return JSON.parse(e).state;
	} catch {
		return;
	}
}
function Ke(e) {
	return Z(e)?.sfx === !0;
}
function qe(e) {
	return Je(Z(e)?.volume);
}
function Je(e) {
	return typeof e != "number" || Number.isNaN(e) ? Ge : Math.min(100, Math.max(0, Math.round(e)));
}
//#endregion
//#region serve/web/assets/src/scene.ts
function Ye() {
	let e = globalThis.localStorage?.getItem("t20-ui") ?? null;
	return {
		som: Ke(e),
		volume: qe(e)
	};
}
var Q = Ye(), Xe = Ue();
function $(e) {
	Q.som && (e === "hover" && window.matchMedia?.("(pointer: coarse)").matches || Xe.play(e, Q.volume / 100));
}
function Ze(e) {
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
		return Q.som = !Q.som, X({
			sfx: Q.som,
			volume: Q.volume
		}), Q.som && $("select"), Q.som;
	},
	volume(e) {
		return Q.volume = Math.min(100, Math.max(0, Math.round(e))), X({
			sfx: Q.som,
			volume: Q.volume
		}), Q.volume;
	},
	telaCheia() {
		return document.fullscreenElement ? (document.exitFullscreen(), !1) : (document.documentElement.requestFullscreen?.(), !0);
	},
	temTelaCheia() {
		return typeof document.documentElement.requestFullscreen == "function";
	},
	preferencias() {
		return { ...Q };
	},
	cue: $,
	copyText: a,
	framePicture: ce,
	croppedPicture: k,
	pieceToKeep: le,
	showDoll: ie,
	siftLibrary: fe,
	markReadyPicture: pe
}, c(document), n(document), de(document), oe(document), e(), t();
var Qe = () => document.querySelector("[data-slot=\"scene-shell\"]");
Se({
	root: Qe,
	onEscape: () => {
		let e = Qe()?.dataset.voltar;
		e && (window.location.href = e);
	},
	sfx: $
}), document.addEventListener("pointerover", (e) => {
	e.target?.closest?.("[data-cue-hover]") && $("hover");
}, !0), document.addEventListener("click", (e) => {
	e.target?.closest?.("[data-cue-select]") && $("select");
});
for (let e of ["beforetoggle", "toggle"]) document.addEventListener(e, (e) => {
	let t = e.target;
	t?.matches?.("[popover]") && e.newState === "open" && Ze(t);
}, !0);
//#endregion
