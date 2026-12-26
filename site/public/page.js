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

// Bloodshot: a while after loading, blood runs down the picture and leaves its twin behind,
// the same frame rendered with --set blood=on. Without motion, the picture stays as it is.
async function bleed() {
  const hero = document.querySelector(".hero"), under = hero.querySelector("img");
  const gore = Object.assign(new Image(), { src: "/img/parade_blood.webp", alt: "", className: "gore" });
  await Promise.all([gore.decode(), new Promise(r => setTimeout(r, 2200))]);
  const canvas = document.createElement("canvas"), g = canvas.getContext("2d");
  canvas.setAttribute("aria-hidden", "true");
  under.after(canvas);
  const RUN = 5200, clamp = v => Math.min(Math.max(v, 0), 1), soft = v => v * v * (3 - 2 * v);
  const drips = Array.from({ length: 15 }, (_, i) => ({
    x: (i + .5 + .7 * (Math.random() - .5)) / 15, w: .5 + Math.random(), lead: .12 + .5 * Math.random() ** 1.5, late: .22 * Math.random()
  }));
  let began = 0;
  requestAnimationFrame(function draw(now) {
    began ||= now;
    const u = (now - began) / RUN;
    if (u >= 1) { under.after(gore); canvas.remove(); return; }
    const W = under.clientWidth, H = under.clientHeight, d = Math.min(devicePixelRatio, 2);
    if (canvas.width !== Math.round(W * d) || canvas.height !== Math.round(H * d)) {
      canvas.width = Math.round(W * d); canvas.height = Math.round(H * d);
    }
    g.setTransform(d, 0, 0, d, 0, 0);
    g.clearRect(0, 0, W, H);
    const fade = Math.max(H * .42, 180), wide = Math.min(Math.max(W / 62, 9), 20);
    const curtain = -30 + (H + fade + 60) * u ** 1.7;
    const runs = drips.map(q => ({ x: q.x * W, w: q.w * wide, y: curtain + q.lead * H * soft(clamp((u - q.late) * 2.4)) }));
    // The edge of the blood: a slow wave, with a rounded run wherever it breaks away.
    const edge = x => {
      let y = curtain + 9 * Math.sin(x / 71) + 6 * Math.sin(x / 29 + 2);
      for (const q of runs) {
        const o = Math.abs(x - q.x) / q.w;
        y = Math.max(y, o < 1 ? q.y - q.w * (1 - Math.sqrt(1 - o * o)) : curtain + (q.y - q.w - curtain) * Math.exp(-7 * (o - 1)));
      }
      return y;
    };
    const path = new Path2D();
    path.moveTo(0, -20);
    for (let x = 0; x <= W + 2; x += 1.5) path.lineTo(x, edge(x));
    path.lineTo(W + 2, -20);
    path.closePath();
    g.save();
    g.clip(path);
    const k = Math.max(W / gore.naturalWidth, H / gore.naturalHeight), w = gore.naturalWidth * k, h = gore.naturalHeight * k;
    g.drawImage(gore, (W - w) * .44, H - h, w, h);
    // Thick at the front, thin further up, until only the twin is left.
    const film = g.createLinearGradient(0, curtain - fade, 0, curtain + 20);
    film.addColorStop(0, "rgb(120 4 8 / 0)"); film.addColorStop(.55, "rgb(128 4 9 / .72)"); film.addColorStop(1, "rgb(138 5 10)");
    g.fillStyle = film;
    g.fillRect(0, 0, W, H);
    g.lineWidth = 7; g.strokeStyle = "rgb(72 0 4 / .55)"; g.stroke(path);
    g.restore();
    g.lineCap = "round"; g.strokeStyle = "rgb(255 190 180 / .5)";
    for (const q of runs) {
      if (q.y - curtain < q.w * 3) continue;
      g.lineWidth = q.w * .2;
      g.beginPath(); g.moveTo(q.x - q.w * .45, q.y - q.w * 2.6); g.lineTo(q.x - q.w * .45, q.y - q.w * 1.1); g.stroke();
    }
    requestAnimationFrame(draw);
  });
}
if (!matchMedia("(prefers-reduced-motion: reduce)").matches) bleed();
