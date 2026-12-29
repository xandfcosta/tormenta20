//#region serve/web/assets/src/lib/float-card.ts
var e = "t20-float-card", t = "t20-float-fold", n = "t20-float-fold-once", r = 8, i = 12;
function a(e) {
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
function o(e, t, n) {
	return {
		x: Math.min(Math.max(0, e.x), Math.max(0, n.width - t.width)),
		y: Math.min(Math.max(0, e.y), Math.max(0, n.height - t.height))
	};
}
function s(e) {
	return getComputedStyle(e).position === "fixed";
}
var c = /* @__PURE__ */ new Map();
function l(e, t) {
	e.style.setProperty("--float-x", `${t.x}px`), e.style.setProperty("--float-y", `${t.y}px`), e.id && c.set(e.id, t);
}
function u(e) {
	return c.has(e.id) && e.hasAttribute("data-float") && !e.style.getPropertyValue("--float-y");
}
function d(e, t) {
	l(e, o(t, e.getBoundingClientRect(), {
		width: window.innerWidth,
		height: window.innerHeight
	}));
}
function f(e) {
	for (let t of document.querySelectorAll("[data-float]")) {
		g(t, e);
		let n = t.id ? c.get(t.id) : void 0;
		n && !t.style.getPropertyValue("--float-x") && l(t, n);
	}
}
function p(t) {
	return t.id === "table-attack" || !t.id ? e : `${e}:${t.id}`;
}
function m(e) {
	return `${e.hasAttribute("data-float-fleeting") ? n : t}:${e.id}`;
}
function h(e) {
	for (let t = e.length - 1; t >= 0; t--) {
		let r = e.key(t);
		if (!r?.startsWith(`${n}:`)) continue;
		let i = r.slice(20);
		document.querySelector(`#${CSS.escape(i)}[data-float]`) || e.removeItem(r);
	}
}
function g(e, t) {
	t.getItem(m(e)) && !e.hasAttribute("data-folded") && e.setAttribute("data-folded", ""), e.querySelector("[data-float-fold]")?.setAttribute("aria-expanded", e.hasAttribute("data-folded") ? "false" : "true");
}
function _() {
	let e = document.querySelector("[data-float-floor]");
	return e ? e.getBoundingClientRect().top : window.innerHeight;
}
function v(e) {
	h(e);
	let t = [];
	for (let n of document.querySelectorAll("[data-float]")) {
		if (g(n, e), !s(n)) continue;
		let r = a(e.getItem(p(n)));
		r ? d(n, r) : t.push(n);
	}
	let n = _() - i;
	for (let e of t.reverse()) {
		let t = e.getBoundingClientRect();
		n -= t.height, l(e, {
			x: Math.max(i, window.innerWidth - t.width - i),
			y: Math.max(i, n)
		}), n -= r;
	}
}
function y(e = window.localStorage) {
	let t = null;
	document.addEventListener("pointerdown", (e) => {
		let n = e.target?.closest("[data-float-handle]"), r = n?.closest("[data-float]");
		if (!r || !s(r) || e.target.closest("button, a, input")) return;
		let i = r.getBoundingClientRect();
		t = {
			card: r,
			dx: e.clientX - i.left,
			dy: e.clientY - i.top,
			pointer: e.pointerId
		}, n.setPointerCapture(e.pointerId), r.dataset.dragging = "", e.preventDefault();
	}), document.addEventListener("pointermove", (e) => {
		!t || e.pointerId !== t.pointer || d(t.card, {
			x: e.clientX - t.dx,
			y: e.clientY - t.dy
		});
	});
	let n = (n) => {
		if (!t || n.pointerId !== t.pointer) return;
		let r = t.card.getBoundingClientRect();
		e.setItem(p(t.card), JSON.stringify({
			x: Math.round(r.left),
			y: Math.round(r.top)
		})), delete t.card.dataset.dragging, t = null;
	};
	document.addEventListener("pointerup", n), document.addEventListener("pointercancel", n), document.addEventListener("click", (t) => {
		let n = (t.target?.closest("[data-float-fold]"))?.closest("[data-float]");
		n && (n.toggleAttribute("data-folded") ? e.setItem(m(n), "1") : e.removeItem(m(n)), v(e));
	});
	let r = 0, i = () => {
		r ||= requestAnimationFrame(() => {
			r = 0, v(e);
		});
	}, a = new ResizeObserver(i), o = () => {
		f(e);
		for (let e of document.querySelectorAll("[data-float]")) a.observe(e);
		i();
	};
	new MutationObserver(o).observe(document.body, {
		subtree: !0,
		childList: !0
	}), new MutationObserver((e) => {
		e.some((e) => u(e.target)) && o();
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeFilter: ["style"]
	}), window.addEventListener("resize", i), o();
}
//#endregion
//#region serve/web/assets/src/lib/turn-juice.ts
function b(e) {
	return !!e && typeof e.animate == "function";
}
function x(e, t) {
	if (!b(e)) return;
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
function S(e) {
	b(e) && e.animate([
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
function C(e) {
	b(e) && e.animate([{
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
function w(e) {
	if (!e) return null;
	let t = /--col:\s*(-?\d+)/.exec(e), n = /--lin:\s*(-?\d+)/.exec(e);
	return !t || !n ? null : {
		col: Number(t[1]),
		lin: Number(n[1])
	};
}
function T(e, t, n, r) {
	if (!b(e)) return;
	let i = (t.col - n.col) * r, a = (t.lin - n.lin) * r;
	i === 0 && a === 0 || e.animate([{ transform: `translate(${i}px, ${a}px)` }, { transform: "translate(0, 0)" }], {
		duration: 200,
		easing: "cubic-bezier(0.22, 1, 0.36, 1)"
	});
}
//#endregion
//#region serve/web/assets/src/table.ts
var E = "(prefers-reduced-motion: reduce)";
function D(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "style") continue;
			let t = e.target;
			if (!t.classList?.contains("board-token") || t.classList.contains("board-token-ghost")) continue;
			let n = w(e.oldValue), r = w(t.getAttribute("style"));
			if (!n || !r) continue;
			let i = Number.parseFloat(getComputedStyle(t).getPropertyValue("--quadrado"));
			!Number.isFinite(i) || i <= 0 || T(t, n, r, i);
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeOldValue: !0,
		attributeFilter: ["style"]
	});
}
function O(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "aria-valuenow") continue;
			let t = e.target, n = Number(e.oldValue), r = Number(t.getAttribute("aria-valuenow"));
			if (!Number.isFinite(n) || !Number.isFinite(r) || n === r) continue;
			let i = t.closest("li, .ds-row");
			i && requestAnimationFrame(() => x(i, { curou: r > n }));
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeOldValue: !0,
		attributeFilter: ["aria-valuenow"]
	});
}
function k(e) {
	let t = /^\s*(-?\d+)\s*\//.exec(e ?? "");
	return t ? Number(t[1]) : null;
}
function A(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			let t = e.target, n = t.parentElement;
			if (!n?.hasAttribute("data-vital")) continue;
			let r = k(e.oldValue), i = k(t.textContent);
			if (r === null || i === null || r === i) continue;
			let a = n.parentElement;
			a && requestAnimationFrame(() => x(a, { curou: i > r }));
		}
	}).observe(document.body, {
		subtree: !0,
		characterData: !0,
		characterDataOldValue: !0
	});
}
function j(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) {
			if (e.attributeName !== "aria-current") continue;
			let t = e.target;
			t.getAttribute("aria-current") === "true" && S(t);
		}
	}).observe(document.body, {
		subtree: !0,
		attributes: !0,
		attributeFilter: ["aria-current"]
	});
}
function M(e) {
	new MutationObserver((t) => {
		if (!e.matches) for (let e of t) for (let t of e.addedNodes) {
			if (t.nodeType !== Node.ELEMENT_NODE) continue;
			let e = t, n = e.matches("[data-condicao]") ? [e] : [...e.querySelectorAll("[data-condicao]")];
			for (let e of n) C(e);
		}
	}).observe(document.body, {
		subtree: !0,
		childList: !0
	});
}
var N = window.matchMedia(E);
D(N), O(N), A(N), j(N), M(N), y();
//#endregion
