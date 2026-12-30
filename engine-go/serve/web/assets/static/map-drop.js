//#region serve/web/assets/src/lib/map-drop.ts
var e = "application/x-t20-creature-", t = "application/x-t20-piece";
function n() {
	document.addEventListener("dragstart", (n) => {
		let r = n.target.closest?.("[data-library-piece]");
		if (r?.dataset.libraryPiece && n.dataTransfer) {
			n.dataTransfer.clearData(), n.dataTransfer.setData(t, r.dataset.libraryPiece), n.dataTransfer.effectAllowed = "copy";
			return;
		}
		let i = n.target.closest?.("[data-creature]");
		!i?.dataset.creature || !n.dataTransfer || (n.dataTransfer.clearData(), n.dataTransfer.setData(e + (i.dataset.creatureSide ?? "1"), i.dataset.creature), n.dataTransfer.effectAllowed = "copy");
	});
}
function r(t, n) {
	if (i(t)) return 1;
	if (!n) return null;
	let r = t.dataTransfer?.types.find((t) => t.startsWith(e));
	return r ? Number(r.slice(27)) : null;
}
var i = (e) => e.dataTransfer?.types.includes(t) ?? !1;
function a(e, t) {
	let n = t.getBoundingClientRect(), r = n.width / t.offsetWidth || 1, i = (e) => Number.parseFloat(t.style.getPropertyValue(e)) || 0, [a, o, s] = [
		i("--quadrado"),
		i("--vista-x"),
		i("--vista-y")
	], c = Math.floor(((e.clientX - n.left) / r + o) / a), l = Math.floor(((e.clientY - n.top) / r + s) / a);
	return {
		x: c,
		y: l,
		left: n.left + (c * a - o) * r,
		top: n.top + (l * a - s) * r,
		size: a * r
	};
}
function o(n, { takesCreatures: o, say: s }) {
	let c = () => n.hidden = !0;
	document.addEventListener("dragover", (e) => {
		let t = r(e, o);
		if (t === null) return;
		let c = e.target.closest(".board-scene");
		if (s(c ? i(e) ? "Solte para pôr a peça nesta casa" : "Solte para pôr na fila e nesta casa" : "Leve até o mapa"), n.hidden = c === null, !c) return;
		e.preventDefault(), e.dataTransfer && (e.dataTransfer.dropEffect = "copy");
		let { left: l, top: u, size: d } = a(e, c);
		Object.assign(n.style, {
			left: `${l}px`,
			top: `${u}px`,
			width: `${d * t}px`,
			height: `${d * t}px`
		});
	}), document.addEventListener("drop", (n) => {
		let s = r(n, o), l = n.target.closest(".board-scene");
		if (c(), s === null || !l) return;
		n.preventDefault();
		let { x: u, y: d } = a(n, l), f = (e, t) => l.dispatchEvent(new CustomEvent(e, {
			bubbles: !0,
			detail: {
				...t,
				square: {
					x: u,
					y: d
				}
			}
		}));
		i(n) ? f("piece-dropped", { piece: JSON.parse(n.dataTransfer?.getData(t) ?? "{}") }) : f("creature-dropped", { creature: n.dataTransfer?.getData(e + s) });
	}), document.addEventListener("dragend", c), document.addEventListener("dragleave", (e) => e.relatedTarget === null && c());
}
function s() {
	let e = document.querySelector("#draft [data-creature-mark]");
	e && o(e, {
		takesCreatures: !1,
		say: () => {}
	});
}
//#endregion
export { n, o as r, s as t };
