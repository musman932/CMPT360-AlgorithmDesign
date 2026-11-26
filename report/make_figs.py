"""Figures for the report, drawn from results/*.csv (no titles baked in).

Usage (from the repo root): python report/make_figs.py [results_dir]
Needs matplotlib, pandas, numpy (requirements.txt)."""
import sys, pathlib, numpy as np, pandas as pd, matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
HERE = pathlib.Path(__file__).resolve().parent
R = sys.argv[1] if len(sys.argv) > 1 else str(HERE.parent / "results")
OUT = str(HERE / "figs") + "/"
FAST, BASE = "#257de0", "#f47230"
INK, MUTED, GRID = "#191919", "#666666", "#e6e6e6"
plt.rcParams.update({
    "font.family": "Liberation Serif", "font.size": 8, "axes.labelsize": 8,
    "xtick.labelsize": 7, "ytick.labelsize": 7, "legend.fontsize": 7,
    "axes.edgecolor": MUTED, "axes.labelcolor": INK, "xtick.color": MUTED,
    "ytick.color": MUTED, "axes.grid": True, "grid.color": GRID, "grid.linewidth": 0.6,
    "axes.spines.top": False, "axes.spines.right": False, "lines.linewidth": 1.6,
    "lines.markersize": 4.5, "savefig.dpi": 300, "savefig.bbox": "tight",
    "savefig.pad_inches": 0.02, "legend.frameon": False,
})
ST = {"fasterAlgo": dict(color=FAST, marker="o", label="fasterAlgo"),
      "baseline": dict(color=BASE, marker="s", label="baseline")}
def L(a, e): return pd.read_csv(f"{R}/{a}_{e}.csv")
def m(d, by): return d.groupby(by)["time_ms"].mean().clip(lower=1e-3)

# Fig: runtime vs n
fig, ax = plt.subplots(figsize=(3.3, 2.25))
for a in ["baseline", "fasterAlgo"]:
    d = m(L(a, "n"), "n"); f = d[d.index >= 60]
    s, c = np.polyfit(np.log10(f.index), np.log10(f.values), 1)
    st = dict(ST[a]); st["label"] = f"{a} (fitted slope {s:.2f})"
    ax.plot(d.index, d.values, **st, mec="white", mew=0.6)
    xs = np.array([60, f.index.max()])
    ax.plot(xs, 10 ** (c + s * np.log10(xs)), ls="--", lw=0.9, color=MUTED)
ax.axhline(60000, color=MUTED, lw=0.8, ls=":")
ax.text(11, 60000 * 1.25, "60 s limit", fontsize=7, color=MUTED)
ax.set(xscale="log", yscale="log", xlabel="string length $n$", ylabel="time (ms)")
ax.set_xlim(9, 500); ax.legend(loc="upper left", bbox_to_anchor=(0, 0.93))
fig.savefig(OUT + "n.pdf"); plt.close(fig)

# Fig: sigma (time and |X|)
fig, (a1, a2) = plt.subplots(1, 2, figsize=(3.3, 1.75))
for a in ["baseline", "fasterAlgo"]:
    d = L(a, "sigma"); t = m(d, "sigma")
    a1.plot(t.index, t.values, **ST[a], mec="white", mew=0.6)
x = L("fasterAlgo", "sigma").groupby("sigma").x_len.mean()
a2.plot(x.index, x.values, color=INK, marker="o", mec="white", mew=0.6)
a1.set(xscale="log", yscale="log", xlabel="alphabet size $\\sigma$", ylabel="time (ms)")
a2.set(xscale="log", xlabel="alphabet size $\\sigma$", ylabel="optimal $|X|$")
for a_ in (a1, a2):
    a_.set_xticks([2, 4, 8, 16, 26]); a_.set_xticklabels(["2", "4", "8", "16", "26"]); a_.minorticks_off()
a1.legend(loc="center left", bbox_to_anchor=(0, 0.6))
a1.set_title("(a) time", fontsize=8); a2.set_title("(b) answer (both equal)", fontsize=8)
fig.tight_layout(w_pad=1.0); fig.savefig(OUT + "sigma.pdf"); plt.close(fig)

# Fig: special cases, 4 panels
fig, ax = plt.subplots(1, 4, figsize=(7.0, 1.8))
for a in ["baseline", "fasterAlgo"]:
    b = L(a, "bounded")
    t3 = m(b[b.k == 3], "n"); ax[0].plot(t3.index, t3.values, **ST[a], mec="white", mew=0.6)
    s = np.polyfit(np.log10(t3.index), np.log10(t3.values), 1)[0]
    if a == "baseline": ax[0].text(62, 2000, f"slope {s:.1f}", fontsize=7, color=INK)
    else: ax[0].text(120, 0.03, f"slope {s:.1f}", fontsize=7, color=INK)
    bt = m(b[b.n == 180], "k"); ax[1].plot(bt.index, bt.values, **ST[a], mec="white", mew=0.6)
    nc = L(a, "nearcube"); nc["d"] = nc.n - 3 * nc.k
    dd = m(nc[nc.n == 120], "d"); ax[2].plot(dd.index, dd.values, **ST[a], mec="white", mew=0.6)
nc = L("fasterAlgo", "nearcube"); nc["d"] = nc.n - 3 * nc.k
big = m(nc[nc.n > 120], "n"); ax[3].plot(big.index, big.values, **ST["fasterAlgo"], mec="white", mew=0.6)
ax[0].set(xscale="log", yscale="log", xlabel="$n$", ylabel="time (ms)"); ax[0].set_ylim(0.015, 6e4)
ax[0].set_xticks([60, 120, 270]); ax[0].set_xticklabels(["60", "120", "270"]); ax[0].minorticks_off()
ax[1].set(yscale="log", xlabel="copies per letter $t$")
ax[2].set(yscale="log", xlabel="extra letters $d$")
ax[3].set(xscale="log", yscale="log", xlabel="$n$")
ax[3].set_xticks([300, 600, 1200, 2400]); ax[3].set_xticklabels(["300", "600", "1200", "2400"]); ax[3].minorticks_off()
ttl = ["(a) $t=3$, growing $n$", "(b) $n=180$, growing $t$", "(c) near-cube, $n=120$", "(d) near-cube, $d=30$"]
for a_, tt in zip(ax, ttl): a_.set_title(tt, fontsize=8)
ax[2].legend(loc="center left", bbox_to_anchor=(0, 0.62))
fig.tight_layout(w_pad=0.6); fig.savefig(OUT + "special.pdf"); plt.close(fig)

# Appendix: planted
fig, (a1, a2) = plt.subplots(1, 2, figsize=(5.0, 1.9))
lab = ["random", "$k$=10", "$k$=20", "$k$=30", "$k$=40"]
for a in ["baseline", "fasterAlgo"]:
    d = L(a, "planted"); d["kk"] = d.k.fillna(0)
    t = m(d, "kk"); a1.plot(range(5), t.values, **ST[a], mec="white", mew=0.6)
x = L("fasterAlgo", "planted"); x["kk"] = x.k.fillna(0); xx = x.groupby("kk").x_len.mean()
a2.bar(range(5), xx.values, color=FAST, width=0.6)
a2.plot(range(1, 5), [10, 20, 30, 40], ls="none", marker="_", ms=14, color=INK, mew=1.5, label="planted $k$")
for a_ in (a1, a2): a_.set_xticks(range(5)); a_.set_xticklabels(lab)
a1.set(yscale="log", ylabel="time (ms)"); a2.set(ylabel="optimal $|X|$"); a2.grid(axis="x", visible=False)
a1.legend(); a2.legend(loc="upper left")
a1.set_title("(a) time", fontsize=8); a2.set_title("(b) answer vs planted $k$", fontsize=8)
fig.tight_layout(); fig.savefig(OUT + "planted.pdf"); plt.close(fig)
print("ok")
