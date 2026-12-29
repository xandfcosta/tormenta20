//#region serve/web/assets/src/lib/float-card.ts
var e = "t20-float-card", t = "t20-float-fold", n = "t20-float-fold-once", r = 8, i = 12, a = 160;
function o(e) {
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
function s(e, t, n) {
	return {
		x: Math.min(Math.max(0, e.x), Math.max(0, n.width - t.width)),
		y: Math.min(Math.max(0, e.y), Math.max(0, n.height - t.height))
	};
}
function c(e) {
	return getComputedStyle(e).position === "fixed";
}
var l = /* @__PURE__ */ new Map();
function u(e, t) {
	e.style.setProperty("--float-x", `${t.x}px`), e.style.setProperty("--float-y", `${t.y}px`), e.id && l.set(e.id, t);
}
function d(e) {
	return l.has(e.id) && e.hasAttribute("data-float") && !e.style.getPropertyValue("--float-y");
}
function f(e, t) {
	u(e, s(t, e.getBoundingClientRect(), {
		width: window.innerWidth,
		height: window.innerHeight
	}));
}
function p(e) {
	for (let t of document.querySelectorAll("[data-float]")) {
		_(t, e);
		let n = t.id ? l.get(t.id) : void 0;
		if (!n || t.style.getPropertyValue("--float-x")) continue;
		u(t, n);
		let r = S.get(t.id);
		r && t.style.setProperty("--float-room", r);
	}
}
function m(t) {
	return t.id === "table-attack" || !t.id ? e : `${e}:${t.id}`;
}
function h(e) {
	return `${e.hasAttribute("data-float-fleeting") ? n : t}:${e.id}`;
}
function g(e) {
	for (let t = e.length - 1; t >= 0; t--) {
		let r = e.key(t);
		if (!r?.startsWith(`${n}:`)) continue;
		let i = r.slice(20);
		document.querySelector(`#${CSS.escape(i)}[data-float]`) || e.removeItem(r);
	}
}
function _(e, t) {
	v(e, e.hasAttribute("data-folded") || x.has(e.id) || t.getItem(h(e)) !== null);
}
function v(e, t) {
	e.toggleAttribute("data-folded", t), e.querySelector("[data-float-fold]")?.setAttribute("aria-expanded", t ? "false" : "true");
}
function y() {
	let e = document.querySelector("[data-float-floor]");
	return e ? e.getBoundingClientRect().top : window.innerHeight;
}
function b() {
	let e = document.querySelector("[data-float-ceiling]");
	return Math.max(i, e ? e.getBoundingClientRect().top : 0);
}
var x = /* @__PURE__ */ new Set(), S = /* @__PURE__ */ new Map(), C = "";
function w(e) {
	e.style.removeProperty("--float-room"), S.delete(e.id), x.delete(e.id) && (e.setAttribute("data-measuring", ""), v(e, !1));
}
function T(e, t) {
	S.set(e.id, `${t}px`), e.style.setProperty("--float-room", `${t}px`);
}
function E(e, t) {
	for (;;) {
		let n = e.map((e) => ({
			card: e,
			height: e.getBoundingClientRect().height
		})), i = n.reduce((e, { height: t }) => e + t, r * (e.length - 1)) - t;
		if (i <= 0) return;
		let o = n.filter(({ card: e }) => !e.hasAttribute("data-folded")).sort((e, t) => t.height - e.height), s = o.reduce((e, { height: t }) => e + Math.max(0, t - a), 0), c = o.length > 1 ? o.filter(({ card: e }) => !e.hasAttribute("data-float-fleeting")) : [], l = c.find(({ card: e }) => e.id !== C) ?? c[0];
		if (s < i && l) {
			x.add(l.card.id), v(l.card, !0);
			continue;
		}
		for (let { card: e, height: t } of o) {
			let n = Math.min(i, Math.max(0, t - a));
			n > 0 && T(e, t - n), i -= n;
		}
		return;
	}
}
function D(e) {
	g(e);
	let t = [], n = /* @__PURE__ */ new Map();
	for (let r of document.querySelectorAll("[data-float]")) {
		if (_(r, e), n.set(r, r.scrollTop), w(r), !c(r)) continue;
		let i = o(e.getItem(m(r)));
		i ? f(r, i) : t.push(r);
	}
	let a = y() - i;
	E(t, a - b());
	for (let e of t.reverse()) {
		let t = e.getBoundingClientRect();
		a -= t.height, u(e, {
			x: Math.max(i, window.innerWidth - t.width - i),
			y: Math.max(i, a)
		}), a -= r;
	}
	for (let [e, t] of n) e.scrollTop !== t && (e.scrollTop = t), e.removeAttribute("data-measuring");
}
function O(e = window.localStorage) {
	let t = null;
	document.addEventListener("pointerdown", (e) => {
		let n = e.target?.closest("[data-float-handle]"), r = n?.closest("[data-float]");
		if (!r || !c(r) || e.target.closest("button, a, input")) return;
		let i = r.getBoundingClientRect();
		t = {
			card: r,
			dx: e.clientX - i.left,
			dy: e.clientY - i.top,
			pointer: e.pointerId
		}, n.setPointerCapture(e.pointerId), r.dataset.dragging = "", e.preventDefault();
	}), document.addEventListener("pointermove", (e) => {
		!t || e.pointerId !== t.pointer || f(t.card, {
			x: e.clientX - t.dx,
			y: e.clientY - t.dy
		});
	});
	let n = (n) => {
		if (!t || n.pointerId !== t.pointer) return;
		let r = t.card.getBoundingClientRect();
		e.setItem(m(t.card), JSON.stringify({
			x: Math.round(r.left),
			y: Math.round(r.top)
		})), delete t.card.dataset.dragging, t = null, D(e);
	};
	document.addEventListener("pointerup", n), document.addEventListener("pointercancel", n), document.addEventListener("click", (t) => {
		let n = (t.target?.closest("[data-float-fold]"))?.closest("[data-float]");
		if (!n) return;
		let r = !n.hasAttribute("data-folded");
		x.delete(n.id), v(n, r), r ? e.setItem(h(n), "1") : e.removeItem(h(n)), r || (C = n.id), D(e);
	});
	let r = 0, i = () => {
		r ||= requestAnimationFrame(() => {
			r = 0, D(e);
		});
	}, a = new ResizeObserver(i), o = () => {
		p(e);
		for (let e of document.querySelectorAll("[data-float]")) a.observe(e);
		i();
	};
	new MutationObserver(o).observe(document.body, {
		subtree: !0,
		childList: !0
	}), new MutationObserver((e) => {
		e.some((e) => d(e.target)) && o();
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeFilter: ["style"]
	}), window.addEventListener("resize", i), o();
}
//#endregion
//#region serve/web/assets/src/lib/turn-juice.ts
function k(e) {
	return !!e && typeof e.animate == "function";
}
function A(e, t) {
	if (!k(e)) return;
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
function j(e) {
	k(e) && e.animate([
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
function M(e) {
	k(e) && e.animate([{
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
function N(e) {
	if (!e) return null;
	let t = /--col:\s*(-?\d+)/.exec(e), n = /--lin:\s*(-?\d+)/.exec(e);
	return !t || !n ? null : {
		col: Number(t[1]),
		lin: Number(n[1])
	};
}
function P(e, t, n, r) {
	if (!k(e)) return;
	let i = (t.col - n.col) * r, a = (t.lin - n.lin) * r;
	i === 0 && a === 0 || e.animate([{ transform: `translate(${i}px, ${a}px)` }, { transform: "translate(0, 0)" }], {
		duration: 200,
		easing: "cubic-bezier(0.22, 1, 0.36, 1)"
	});
}
//#endregion
//#region serve/web/assets/src/table.ts
var F = "(prefers-reduced-motion: reduce)";
function I(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "style") continue;
			let t = e.target;
			if (!t.classList?.contains("board-token") || t.classList.contains("board-token-ghost")) continue;
			let n = N(e.oldValue), r = N(t.getAttribute("style"));
			if (!n || !r) continue;
			let i = Number.parseFloat(getComputedStyle(t).getPropertyValue("--quadrado"));
			!Number.isFinite(i) || i <= 0 || P(t, n, r, i);
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeOldValue: !0,
		attributeFilter: ["style"]
	});
}
function L(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "aria-valuenow") continue;
			let t = e.target, n = Number(e.oldValue), r = Number(t.getAttribute("aria-valuenow"));
			if (!Number.isFinite(n) || !Number.isFinite(r) || n === r) continue;
			let i = t.closest("li, .ds-row");
			i && requestAnimationFrame(() => A(i, { curou: r > n }));
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeOldValue: !0,
		attributeFilter: ["aria-valuenow"]
	});
}
function R(e) {
	let t = /^\s*(-?\d+)\s*\//.exec(e ?? "");
	return t ? Number(t[1]) : null;
}
function z(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			let t = e.target, n = t.parentElement;
			if (!n?.hasAttribute("data-vital")) continue;
			let r = R(e.oldValue), i = R(t.textContent);
			if (r === null || i === null || r === i) continue;
			let a = n.parentElement;
			a && requestAnimationFrame(() => A(a, { curou: i > r }));
		}
	}).observe(document.body, {
		subtree: !0,
		characterData: !0,
		characterDataOldValue: !0
	});
}
function B(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "aria-current") continue;
			let t = e.target;
			t.getAttribute("aria-current") === "true" && j(t);
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeFilter: ["aria-current"]
	});
}
function V(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) for (let t of e.addedNodes) {
			if (t.nodeType !== Node.ELEMENT_NODE) continue;
			let e = t, n = e.matches("[data-condicao]") ? [e] : [...e.querySelectorAll("[data-condicao]")];
			for (let e of n) M(e);
		}
	}).observe(document.body, {
		subtree: !0,
		childList: !0
	});
}
var H = window.matchMedia(F);
I(H), L(H), z(H), B(H), V(H), O();
//#endregion
