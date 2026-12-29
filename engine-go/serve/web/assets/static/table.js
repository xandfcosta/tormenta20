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
//#region serve/web/assets/src/lib/gm-inbox.ts
var h = 8e3, g = 250, _ = 1500;
function v(e) {
	return e.querySelector(":scope > section")?.getAttribute("data-request-key") ?? "";
}
function y(e, t) {
	return t !== "" && t !== e;
}
function b() {
	return [...document.querySelectorAll("#gm-inbox > [data-request]")];
}
function x() {
	return document.getElementById("gm-inbox")?.hasAttribute("data-open") ?? !1;
}
function S(e, t) {
	e.toggleAttribute("data-expanded", t), e.querySelector("[data-request-fold]")?.setAttribute("aria-expanded", t ? "true" : "false");
}
function C(e) {
	e.removeAttribute("data-fresh"), S(e, !1);
}
function w(e) {
	e.setAttribute("data-flash", ""), window.setTimeout(() => e.removeAttribute("data-flash"), _);
}
function T(e) {
	let t = document.querySelector("[data-inbox-said]"), n = e.querySelector(":scope > section")?.getAttribute("aria-label");
	t && n && (t.textContent = `Novo pedido: ${n}`);
}
function E() {
	let e = /* @__PURE__ */ new Map(), t = /* @__PURE__ */ new Map(), n = () => {
		if (!document.hidden) {
			for (let [e, n] of t) {
				if (!e.isConnected || !e.hasAttribute("data-fresh")) {
					t.delete(e);
					continue;
				}
				e.hasAttribute("data-expanded") || e.matches(":hover, :focus-within") || (t.set(e, n + g), n + g >= h && C(e));
			}
			t.size === 0 && i();
		}
	}, r = 0, i = () => {
		window.clearInterval(r), r = 0;
	}, a = (e) => {
		if (T(e), x()) {
			S(e, !0), w(e);
			return;
		}
		e.style.setProperty("--notice-ms", `${h}ms`), e.setAttribute("data-fresh", ""), t.set(e, 0), r ||= window.setInterval(n, g);
	}, o = (t) => {
		for (let n of b()) {
			let r = n.dataset.request ?? "", i = v(n);
			!t && y(e.get(r), i) && a(n), n.querySelector(":scope > section[hidden]") && C(n), e.set(r, i);
		}
	};
	document.addEventListener("click", (e) => {
		let t = e.target, n = t?.closest("#gm-inbox > [data-request]");
		if (!n || !t) return;
		if (t.closest("[data-request-dismiss]")) return C(n);
		let r = t.closest(".ds-strike-head") && !t.closest("button, a, input");
		(t.closest("[data-request-fold]") || r) && S(n, !n.hasAttribute("data-expanded"));
	}), new MutationObserver((e) => {
		if (e.some((e) => e.attributeName === "data-open") && x()) {
			for (let e of b()) e.removeAttribute("data-fresh");
			let e = b().filter((e) => v(e) !== "");
			e[0] && !e.some((e) => e.hasAttribute("data-expanded")) && S(e[0], !0);
		}
		e.some((e) => e.target.closest?.("#gm-inbox")) && o(!1);
	}).observe(document.body, {
		subtree: !0,
		childList: !0,
		attributes: !0,
		attributeFilter: ["data-request-key", "data-open"]
	}), o(!0);
}
//#endregion
//#region serve/web/assets/src/lib/turn-juice.ts
function D(e) {
	return !!e && typeof e.animate == "function";
}
function O(e, t) {
	if (!D(e)) return;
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
function k(e) {
	D(e) && e.animate([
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
function A(e) {
	D(e) && e.animate([{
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
function j(e) {
	if (!e) return null;
	let t = /--col:\s*(-?\d+)/.exec(e), n = /--lin:\s*(-?\d+)/.exec(e);
	return !t || !n ? null : {
		col: Number(t[1]),
		lin: Number(n[1])
	};
}
function M(e, t, n, r) {
	if (!D(e)) return;
	let i = (t.col - n.col) * r, a = (t.lin - n.lin) * r;
	i === 0 && a === 0 || e.animate([{ transform: `translate(${i}px, ${a}px)` }, { transform: "translate(0, 0)" }], {
		duration: 200,
		easing: "cubic-bezier(0.22, 1, 0.36, 1)"
	});
}
//#endregion
//#region serve/web/assets/src/table.ts
var N = "(prefers-reduced-motion: reduce)";
function P(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "style") continue;
			let t = e.target;
			if (!t.classList?.contains("board-token") || t.classList.contains("board-token-ghost")) continue;
			let n = j(e.oldValue), r = j(t.getAttribute("style"));
			if (!n || !r) continue;
			let i = Number.parseFloat(getComputedStyle(t).getPropertyValue("--quadrado"));
			!Number.isFinite(i) || i <= 0 || M(t, n, r, i);
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeOldValue: !0,
		attributeFilter: ["style"]
	});
}
function F(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "aria-valuenow") continue;
			let t = e.target, n = Number(e.oldValue), r = Number(t.getAttribute("aria-valuenow"));
			if (!Number.isFinite(n) || !Number.isFinite(r) || n === r) continue;
			let i = t.closest("li, .ds-row");
			i && requestAnimationFrame(() => O(i, { curou: r > n }));
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeOldValue: !0,
		attributeFilter: ["aria-valuenow"]
	});
}
function I(e) {
	let t = /^\s*(-?\d+)\s*\//.exec(e ?? "");
	return t ? Number(t[1]) : null;
}
function L(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			let t = e.target, n = t.parentElement;
			if (!n?.hasAttribute("data-vital")) continue;
			let r = I(e.oldValue), i = I(t.textContent);
			if (r === null || i === null || r === i) continue;
			let a = n.parentElement;
			a && requestAnimationFrame(() => O(a, { curou: i > r }));
		}
	}).observe(document.body, {
		subtree: !0,
		characterData: !0,
		characterDataOldValue: !0
	});
}
function R(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "aria-current") continue;
			let t = e.target;
			t.getAttribute("aria-current") === "true" && k(t);
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeFilter: ["aria-current"]
	});
}
function z(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) for (let t of e.addedNodes) {
			if (t.nodeType !== Node.ELEMENT_NODE) continue;
			let e = t, n = e.matches("[data-condicao]") ? [e] : [...e.querySelectorAll("[data-condicao]")];
			for (let e of n) A(e);
		}
	}).observe(document.body, {
		subtree: !0,
		childList: !0
	});
}
var B = window.matchMedia(N);
P(B), F(B), L(B), R(B), z(B), m(), E();
//#endregion
