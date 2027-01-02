//#region serve/web/assets/src/lib/board-tilt.ts
var e = .15, t = () => document.querySelector(".board-scene");
function n() {
	let e = t();
	return e.getBoundingClientRect().width / e.offsetWidth || 1;
}
function r() {
	let e = t(), r = e.getBoundingClientRect(), i = n(), a = getComputedStyle(e.querySelector(".board-floor")).transform;
	return {
		scene: e,
		scale: i,
		left: r.left + e.clientLeft * i,
		top: r.top + e.clientTop * i,
		midX: e.clientWidth / 2,
		midY: e.clientHeight / 2,
		tilt: a === "none" ? null : new DOMMatrix(a)
	};
}
function i(e) {
	let t = /* @__PURE__ */ new WeakMap();
	return (n) => {
		let r = t.get(n) ?? e(n);
		return t.set(n, r), r;
	};
}
var a = i(({ clientX: t, clientY: n }) => {
	let { scale: i, left: a, top: o, midX: s, midY: c, tilt: l } = r(), [u, d] = [(t - a) / i, (n - o) / i];
	if (!l) return {
		x: u,
		y: d
	};
	let f = d - c, p = f / Math.max(e, l.m22 - l.m24 * f);
	return {
		x: s + (u - s) * (1 + l.m24 * p),
		y: c + p
	};
});
function o({ x: e, y: t }) {
	let { scale: n, left: i, top: a, midX: o, midY: s, tilt: c } = r();
	if (!c) return {
		left: i + e * n,
		top: a + t * n
	};
	let l = 1 + c.m24 * (t - s);
	return {
		left: i + (o + (e - o) / l) * n,
		top: a + (s + (t - s) * c.m22 / l) * n
	};
}
var s = {
	from: {
		clientX: 0,
		clientY: 0
	},
	foot: {
		clientX: 0,
		clientY: 0
	}
};
function c(e) {
	let t = e.currentTarget.getBoundingClientRect();
	s = {
		from: {
			clientX: e.clientX,
			clientY: e.clientY
		},
		foot: {
			clientX: t.left + t.width / 2,
			clientY: t.top + t.height / 2
		}
	};
}
var l = i((e) => {
	let t = a(s.foot), n = a({
		clientX: s.foot.clientX + e.clientX - s.from.clientX,
		clientY: s.foot.clientY + e.clientY - s.from.clientY
	});
	return {
		x: n.x - t.x,
		y: n.y - t.y
	};
});
function u(e) {
	let { scene: t, scale: n, tilt: i } = r(), a = e.target;
	if (i) return f(t, a);
	let [o, s] = [t.getBoundingClientRect(), a.getBoundingClientRect()];
	return s.width ? {
		x: d(s.left, s.right, o.left, o.right) / n,
		y: d(s.top, s.bottom, o.top, o.bottom) / n
	} : {
		x: 0,
		y: 0
	};
}
var d = (e, t, n, r) => Math.max(0, t - r) - Math.max(0, n - e);
function f(e, t) {
	let n = t.closest(".board-token, .board-marker");
	if (!n) return {
		x: 0,
		y: 0
	};
	let r = (e) => Number.parseFloat(getComputedStyle(n).getPropertyValue(e)) || 0, i = r("--quadrado"), [o, s, c] = [
		r("--col") * i - r("--vista-x"),
		r("--lin") * i - r("--vista-y"),
		r("--pegada") * i
	], l = e.getBoundingClientRect(), u = a({
		clientX: l.left,
		clientY: l.bottom
	}).x;
	return {
		x: d(o, o + c, u, e.clientWidth - u),
		y: d(s, s + c, 0, e.clientHeight)
	};
}
//#endregion
//#region serve/web/assets/src/lib/map-drop.ts
var p = "application/x-t20-creature-", m = "application/x-t20-piece";
function h() {
	document.addEventListener("dragstart", (e) => {
		let t = e.target.closest?.("[data-library-piece]");
		if (t?.dataset.libraryPiece && e.dataTransfer) {
			e.dataTransfer.clearData(), e.dataTransfer.setData(m, t.dataset.libraryPiece), e.dataTransfer.effectAllowed = "copy";
			return;
		}
		let n = e.target.closest?.("[data-creature]");
		!n?.dataset.creature || !e.dataTransfer || (e.dataTransfer.clearData(), e.dataTransfer.setData(p + (n.dataset.creatureSide ?? "1"), n.dataset.creature), e.dataTransfer.effectAllowed = "copy");
	});
}
function g(e, t) {
	if (_(e)) return 1;
	if (!t) return null;
	let n = e.dataTransfer?.types.find((e) => e.startsWith(p));
	return n ? Number(n.slice(27)) : null;
}
var _ = (e) => e.dataTransfer?.types.includes(m) ?? !1;
function v(e, t, n) {
	let r = (e) => Number.parseFloat(t.style.getPropertyValue(e)) || 0, [i, s, c] = [
		r("--quadrado"),
		r("--vista-x"),
		r("--vista-y")
	], l = a(e), [u, d] = [Math.floor((l.x + s) / i), Math.floor((l.y + c) / i)], f = (e, t) => o({
		x: (u + e) * i - s,
		y: (d + t) * i - c
	}), [p, m, h] = [
		f(0, 0),
		f(0, n),
		f(n, n)
	], g = Math.min(p.left, m.left);
	return {
		x: u,
		y: d,
		left: g,
		top: p.top,
		width: Math.max(h.left, f(n, 0).left) - g,
		height: m.top - p.top
	};
}
function y(e, { takesCreatures: t, say: n }) {
	let r = () => e.hidden = !0;
	document.addEventListener("dragover", (r) => {
		let i = g(r, t);
		if (i === null) return;
		let a = r.target.closest(".board-scene");
		if (n(a ? _(r) ? "Solte para pôr a peça nesta casa" : "Solte para pôr na fila e nesta casa" : "Leve até o mapa"), e.hidden = a === null, !a) return;
		r.preventDefault(), r.dataTransfer && (r.dataTransfer.dropEffect = "copy");
		let { left: o, top: s, width: c, height: l } = v(r, a, i);
		Object.assign(e.style, {
			left: `${o}px`,
			top: `${s}px`,
			width: `${c}px`,
			height: `${l}px`
		});
	}), document.addEventListener("drop", (e) => {
		let n = g(e, t), i = e.target.closest(".board-scene");
		if (r(), n === null || !i) return;
		e.preventDefault();
		let { x: a, y: o } = v(e, i, n), s = (e, t) => i.dispatchEvent(new CustomEvent(e, {
			bubbles: !0,
			detail: {
				...t,
				square: {
					x: a,
					y: o
				}
			}
		}));
		_(e) ? s("piece-dropped", { piece: JSON.parse(e.dataTransfer?.getData(m) ?? "{}") }) : s("creature-dropped", { creature: e.dataTransfer?.getData(p + n) });
	}), document.addEventListener("dragend", r), document.addEventListener("dragleave", (e) => e.relatedTarget === null && r());
}
function b() {
	let e = document.querySelector("#draft [data-creature-mark]");
	e && y(e, {
		takesCreatures: !1,
		say: () => {}
	});
}
//#endregion
export { a, c, l as i, h as n, u as o, y as r, n as s, b as t };
