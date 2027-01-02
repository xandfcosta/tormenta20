//#region serve/web/assets/src/lib/board-tilt.ts
var e = .15;
function t() {
	let e = document.querySelector(".board-scene"), t = e.getBoundingClientRect(), n = t.width / e.offsetWidth || 1, r = getComputedStyle(e.querySelector(".board-floor")).transform;
	return {
		scene: e,
		scale: n,
		left: t.left + e.clientLeft * n,
		top: t.top + e.clientTop * n,
		midX: e.clientWidth / 2,
		midY: e.clientHeight / 2,
		tilt: r === "none" ? null : new DOMMatrix(r)
	};
}
function n({ clientX: n, clientY: r }) {
	let { scale: i, left: a, top: o, midX: s, midY: c, tilt: l } = t(), [u, d] = [(n - a) / i, (r - o) / i];
	if (!l) return {
		x: u,
		y: d
	};
	let f = d - c, p = f / Math.max(e, l.m22 - l.m24 * f);
	return {
		x: s + (u - s) * (1 + l.m24 * p),
		y: c + p
	};
}
function r({ x: e, y: n }) {
	let { scale: r, left: i, top: a, midX: o, midY: s, tilt: c } = t();
	if (!c) return {
		left: i + e * r,
		top: a + n * r
	};
	let l = 1 + c.m24 * (n - s);
	return {
		left: i + (o + (e - o) / l) * r,
		top: a + (s + (n - s) * c.m22 / l) * r
	};
}
var i = {
	from: {
		clientX: 0,
		clientY: 0
	},
	foot: {
		clientX: 0,
		clientY: 0
	}
};
function a(e) {
	let t = e.currentTarget.getBoundingClientRect();
	i = {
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
function o(e) {
	let t = n(i.foot), r = n({
		clientX: i.foot.clientX + e.clientX - i.from.clientX,
		clientY: i.foot.clientY + e.clientY - i.from.clientY
	});
	return {
		x: r.x - t.x,
		y: r.y - t.y
	};
}
function s(e) {
	let { scene: n, scale: r, tilt: i } = t(), a = e.target;
	if (i) return l(n, a);
	let [o, s] = [n.getBoundingClientRect(), a.getBoundingClientRect()];
	return s.width ? {
		x: c(s.left, s.right, o.left, o.right) / r,
		y: c(s.top, s.bottom, o.top, o.bottom) / r
	} : {
		x: 0,
		y: 0
	};
}
var c = (e, t, n, r) => Math.max(0, t - r) - Math.max(0, n - e);
function l(e, t) {
	let n = t.closest(".board-token, .board-marker");
	if (!n) return {
		x: 0,
		y: 0
	};
	let r = (e) => Number.parseFloat(getComputedStyle(n).getPropertyValue(e)) || 0, i = r("--quadrado"), [a, o, s] = [
		r("--col") * i - r("--vista-x"),
		r("--lin") * i - r("--vista-y"),
		r("--pegada") * i
	], l = e.clientWidth * .12;
	return {
		x: c(a, a + s, l, e.clientWidth - l),
		y: c(o, o + s, 0, e.clientHeight)
	};
}
//#endregion
//#region serve/web/assets/src/lib/map-drop.ts
var u = "application/x-t20-creature-", d = "application/x-t20-piece";
function f() {
	document.addEventListener("dragstart", (e) => {
		let t = e.target.closest?.("[data-library-piece]");
		if (t?.dataset.libraryPiece && e.dataTransfer) {
			e.dataTransfer.clearData(), e.dataTransfer.setData(d, t.dataset.libraryPiece), e.dataTransfer.effectAllowed = "copy";
			return;
		}
		let n = e.target.closest?.("[data-creature]");
		!n?.dataset.creature || !e.dataTransfer || (e.dataTransfer.clearData(), e.dataTransfer.setData(u + (n.dataset.creatureSide ?? "1"), n.dataset.creature), e.dataTransfer.effectAllowed = "copy");
	});
}
function p(e, t) {
	if (m(e)) return 1;
	if (!t) return null;
	let n = e.dataTransfer?.types.find((e) => e.startsWith(u));
	return n ? Number(n.slice(27)) : null;
}
var m = (e) => e.dataTransfer?.types.includes(d) ?? !1;
function h(e, t, i) {
	let a = (e) => Number.parseFloat(t.style.getPropertyValue(e)) || 0, [o, s, c] = [
		a("--quadrado"),
		a("--vista-x"),
		a("--vista-y")
	], l = n(e), [u, d] = [Math.floor((l.x + s) / o), Math.floor((l.y + c) / o)], f = (e, t) => r({
		x: (u + e) * o - s,
		y: (d + t) * o - c
	}), [p, m, h] = [
		f(0, 0),
		f(0, i),
		f(i, i)
	], g = Math.min(p.left, m.left);
	return {
		x: u,
		y: d,
		left: g,
		top: p.top,
		width: Math.max(h.left, f(i, 0).left) - g,
		height: m.top - p.top
	};
}
function g(e, { takesCreatures: t, say: n }) {
	let r = () => e.hidden = !0;
	document.addEventListener("dragover", (r) => {
		let i = p(r, t);
		if (i === null) return;
		let a = r.target.closest(".board-scene");
		if (n(a ? m(r) ? "Solte para pôr a peça nesta casa" : "Solte para pôr na fila e nesta casa" : "Leve até o mapa"), e.hidden = a === null, !a) return;
		r.preventDefault(), r.dataTransfer && (r.dataTransfer.dropEffect = "copy");
		let { left: o, top: s, width: c, height: l } = h(r, a, i);
		Object.assign(e.style, {
			left: `${o}px`,
			top: `${s}px`,
			width: `${c}px`,
			height: `${l}px`
		});
	}), document.addEventListener("drop", (e) => {
		let n = p(e, t), i = e.target.closest(".board-scene");
		if (r(), n === null || !i) return;
		e.preventDefault();
		let { x: a, y: o } = h(e, i, n), s = (e, t) => i.dispatchEvent(new CustomEvent(e, {
			bubbles: !0,
			detail: {
				...t,
				square: {
					x: a,
					y: o
				}
			}
		}));
		m(e) ? s("piece-dropped", { piece: JSON.parse(e.dataTransfer?.getData(d) ?? "{}") }) : s("creature-dropped", { creature: e.dataTransfer?.getData(u + n) });
	}), document.addEventListener("dragend", r), document.addEventListener("dragleave", (e) => e.relatedTarget === null && r());
}
function _() {
	let e = document.querySelector("#draft [data-creature-mark]");
	e && g(e, {
		takesCreatures: !1,
		say: () => {}
	});
}
//#endregion
export { n as a, o as i, f as n, s as o, g as r, a as s, _ as t };
