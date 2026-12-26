// Shared by both pages. Each page sets `lines` in its own language first.
const num = v => v.toLocaleString(document.documentElement.lang, { minimumFractionDigits: 2 });
const $ = id => document.getElementById(id);
const t = $("t"), frame = $("frame"), out = $("out"), say = $("say");
function show() {
  const i = +t.value, sec = 169 + i / 4;
  frame.style.backgroundPosition = `${i % 6 * 20}% ${Math.floor(i / 6) * 12.5}%`;
  out.textContent = `${num(sec)} s`;
  t.setAttribute("aria-valuetext", out.textContent);
  say.textContent = lines.filter(l => l[0] <= sec).pop()[1];
}
t.addEventListener("input", show); show();
$("strip").innerHTML = [.97, .31, 1, .84, .15, .92, .92, .83, .78, .51, 0, 0].map((v, i) =>
  `<li style="--v:${v}"><i style="background-position:${i % 6 * 20}% ${i > 5 ? 100 : 0}%"></i><b></b>${num(v)}</li>`).join("");
