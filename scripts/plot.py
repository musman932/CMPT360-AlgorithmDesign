#!/usr/bin/env python3
"""Make the report figures from results/<algo>_<experiment>.csv.

Usage:
  python3 scripts/plot.py

Writes figures/fig1_runtime_vs_n.png, fig2_sigma.png, fig3_planted.png,
fig4_bounded.png, fig5_nearcube.png and fig6_ablation.png.
Each algorithm that has a results file is drawn as its own series; a
figure is skipped if its results file does not exist yet.
"""

from pathlib import Path

import matplotlib
import numpy as np
import pandas as pd

matplotlib.use("Agg")
import matplotlib.pyplot as plt  # noqa: E402

ROOT = Path(__file__).resolve().parent.parent
RESULTS = ROOT / "results"
FIGURES = ROOT / "figures"

ALGOS = ["baseline", "fasterAlgo"]          # fixed order -> fixed colors
COLORS = {"baseline": "#2a78d6", "fasterAlgo": "#eb6834"}
MARKERS = {"baseline": "o", "fasterAlgo": "s"}
INK, MUTED, GRID = "#0b0b0b", "#52514e", "#e4e3df"
FIT_FROM_N = 60  # ignore tiny n (start-up overhead) when fitting the slope

plt.rcParams.update({
    "font.size": 9, "axes.titlesize": 10, "axes.labelsize": 9,
    "axes.edgecolor": MUTED, "axes.labelcolor": INK, "text.color": INK,
    "xtick.color": MUTED, "ytick.color": MUTED,
    "axes.spines.top": False, "axes.spines.right": False,
    "axes.grid": True, "axes.axisbelow": True,
    "grid.color": GRID, "grid.linewidth": 0.6,
    "legend.frameon": False, "savefig.dpi": 200, "savefig.bbox": "tight",
})


def load(experiment):
    """All algorithms' rows for one experiment, or an empty frame."""
    frames = [pd.read_csv(p) for a in ALGOS
              if (p := RESULTS / f"{a}_{experiment}.csv").exists()]
    return pd.concat(frames) if frames else pd.DataFrame()


def fig_runtime_vs_n():
    df = load("n")
    if df.empty:
        return
    fig, ax = plt.subplots(figsize=(5, 3.4))
    for algo in [a for a in ALGOS if a in set(df.algo)]:
        d = df[df.algo == algo].groupby("n", as_index=False)["time_ms"].mean()
        d = d[d.time_ms > 0]
        fit = d[d.n >= FIT_FROM_N]
        slope, icpt = np.polyfit(np.log10(fit.n), np.log10(fit.time_ms), 1)
        print(f"{algo}: fitted log-log slope for n >= {FIT_FROM_N}: {slope:.2f}")

        ax.plot(d.n, d.time_ms, marker=MARKERS[algo], markersize=5, linewidth=2,
                color=COLORS[algo], label=f"{algo} (mean of seeds)")
        xs = np.array([fit.n.min(), fit.n.max()])
        ax.plot(xs, 10 ** (icpt + slope * np.log10(xs)), linestyle="--",
                linewidth=1.2, color=MUTED, label=f"{algo} fit: slope {slope:.2f}")
    ax.set_xscale("log")
    ax.set_yscale("log")
    ax.set_xlabel("string length n (log scale)")
    ax.set_ylabel("running time, ms (log scale)")
    ax.set_title("Figure 1: running time vs n (random, σ = 4)")
    ax.legend()
    fig.savefig(FIGURES / "fig1_runtime_vs_n.png")
    plt.close(fig)


def fig_sigma():
    df = load("sigma")
    if df.empty:
        return
    fig, (ax_t, ax_x) = plt.subplots(1, 2, figsize=(7, 3))
    for algo in [a for a in ALGOS if a in set(df.algo)]:
        d = df[df.algo == algo].groupby("sigma", as_index=False)[["time_ms", "x_len"]].mean()
        style = dict(marker=MARKERS[algo], markersize=5, linewidth=2,
                     color=COLORS[algo], label=algo)
        ax_t.plot(d.sigma, d.time_ms, **style)
        ax_x.plot(d.sigma, d.x_len, **style)
    n = int(df.n.iloc[0])
    ax_t.set_ylim(bottom=0)
    ax_x.set_ylim(bottom=0)
    ax_t.set(xlabel="alphabet size σ", ylabel="running time, ms",
             title=f"(a) running time, n = {n}")
    ax_x.set(xlabel="alphabet size σ", ylabel="optimal |X|",
             title=f"(b) answer length, n = {n}")
    for ax in (ax_t, ax_x):
        ax.set_xticks(sorted(df.sigma.unique()))
    ax_t.legend()
    fig.suptitle("Figure 2: effect of alphabet size (random strings)")
    fig.tight_layout()
    fig.savefig(FIGURES / "fig2_sigma.png")
    plt.close(fig)


def fig_planted():
    df = load("planted")
    if df.empty:
        return
    df["label"] = np.where(df.type == "random", "random",
                           "planted k=" + df.k.fillna(0).astype(int).astype(str))
    order = list(dict.fromkeys(df.sort_values(["type", "k"],
                                              ascending=[False, True]).label))
    algos = [a for a in ALGOS if a in set(df.algo)]
    width = 0.8 / len(algos)
    x = np.arange(len(order))

    fig, (ax_t, ax_x) = plt.subplots(1, 2, figsize=(8, 3.2))
    for i, algo in enumerate(algos):
        d = (df[df.algo == algo].groupby("label")[["time_ms", "x_len"]]
             .mean().reindex(order))
        off = x + (i - (len(algos) - 1) / 2) * width
        ax_t.bar(off, d.time_ms, width * 0.9, color=COLORS[algo], label=algo)
        ax_x.bar(off, d.x_len, width * 0.9, color=COLORS[algo], label=algo)

    # Mark the planted k on the answer-length panel.
    ks = [int(l.split("=")[1]) if "=" in l else None for l in order]
    for xi, k in zip(x, ks):
        if k is not None:
            ax_x.plot([xi - 0.4, xi + 0.4], [k, k], color=INK, linewidth=1.2)
    ax_x.plot([], [], color=INK, linewidth=1.2, label="planted k")

    n = int(df.n.iloc[0])
    for ax in (ax_t, ax_x):
        ax.set_xticks(x, order, rotation=20, ha="right")
        ax.grid(axis="x", visible=False)
    ax_t.set(ylabel="running time, ms", title=f"(a) running time, n = {n}")
    ax_x.set(ylabel="optimal |X|", title=f"(b) answer length, n = {n}")
    ax_x.legend()
    fig.suptitle("Figure 3: random strings vs planted cubes (σ = 4)")
    fig.tight_layout()
    fig.savefig(FIGURES / "fig3_planted.png")
    plt.close(fig)


def mean_time(d, by):
    """Mean running time per value of `by`, floored at 1 microsecond so
    that very fast runs can still be drawn on a log axis."""
    g = d.groupby(by, as_index=False)["time_ms"].mean()
    g["time_ms"] = g.time_ms.clip(lower=0.001)
    return g


def fig_bounded():
    """Every letter occurs exactly t times (the k column holds t)."""
    df = load("bounded")
    if df.empty:
        return
    fig, (ax_n, ax_t) = plt.subplots(1, 2, figsize=(7.5, 3.2))
    for algo in [a for a in ALGOS if a in set(df.algo)]:
        d = df[df.algo == algo]
        style = dict(marker=MARKERS[algo], markersize=5, linewidth=2,
                     color=COLORS[algo], label=algo)
        by_n = mean_time(d[d.k == 3], "n")
        ax_n.plot(by_n.n, by_n.time_ms, **style)
        if len(by_n) >= 2:
            slope = np.polyfit(np.log10(by_n.n), np.log10(by_n.time_ms), 1)[0]
            print(f"{algo}: bounded t=3, fitted log-log slope: {slope:.2f}")
        by_t = mean_time(d[d.n == 180], "k")
        ax_t.plot(by_t.k, by_t.time_ms, **style)
    ax_n.set(xscale="log", yscale="log", xlabel="string length n (log scale)",
             ylabel="running time, ms (log scale)", title="(a) t = 3, growing n")
    ax_t.set(yscale="log", xlabel="copies of each letter, t",
             ylabel="running time, ms (log scale)", title="(b) n = 180, growing t")
    ax_n.legend()
    fig.suptitle("Figure 4: every letter occurs exactly t times")
    fig.tight_layout()
    fig.savefig(FIGURES / "fig4_bounded.png")
    plt.close(fig)


def fig_nearcube():
    """A planted cube with d = n - 3k extra letters."""
    df = load("nearcube")
    if df.empty:
        return
    df["d"] = df.n - 3 * df.k
    fig, (ax_d, ax_n) = plt.subplots(1, 2, figsize=(7.5, 3.2))
    for algo in [a for a in ALGOS if a in set(df.algo)]:
        d = df[df.algo == algo]
        style = dict(marker=MARKERS[algo], markersize=5, linewidth=2,
                     color=COLORS[algo], label=algo)
        by_d = mean_time(d[d.n == 120], "d")
        ax_d.plot(by_d.d, by_d.time_ms, **style)
        by_n = mean_time(d[(d.d == 30) & (d.n > 120)], "n")
        if not by_n.empty:
            ax_n.plot(by_n.n, by_n.time_ms, **style)
    ax_d.set(yscale="log", xlabel="extra letters d = n - 3k",
             ylabel="running time, ms (log scale)", title="(a) n = 120, growing d")
    ax_n.set(xscale="log", yscale="log", xlabel="string length n (log scale)",
             ylabel="running time, ms (log scale)",
             title="(b) d = 30, growing n (baseline cannot run)")
    ax_d.legend()
    fig.suptitle("Figure 5: near-cubes (σ = 4)")
    fig.tight_layout()
    fig.savefig(FIGURES / "fig5_nearcube.png")
    plt.close(fig)


def fig_ablation():
    """fasterAlgo with one idea switched off at a time."""
    path = RESULTS / "fasterAlgo_ablation.csv"
    if not path.exists():
        return
    df = pd.read_csv(path)
    df["input"] = np.where(df.type == "random",
                           "random, n = " + df.n.astype(str) + ", σ = " + df.sigma.astype(str),
                           "planted, k = " + df.k.fillna(0).astype(int).astype(str))
    inputs = list(dict.fromkeys(df.input))
    variants = list(dict.fromkeys(df.variant))
    shades = ["#52514e", "#f7cdbb", "#f4b59b", "#f09a78", "#ed8456", "#eb7545", COLORS["fasterAlgo"]]
    shades[0] = COLORS["baseline"]
    width = 0.8 / len(variants)
    x = np.arange(len(inputs))

    fig, ax = plt.subplots(figsize=(7.5, 3.4))
    for i, v in enumerate(variants):
        d = (df[df.variant == v].groupby("input")["time_ms"].mean()
             .clip(lower=0.001).reindex(inputs))
        off = x + (i - (len(variants) - 1) / 2) * width
        ax.bar(off, d, width * 0.9, color=shades[i % len(shades)], label=v)
        print("ablation", v, {k: round(val, 3) for k, val in d.items()})
    ax.set_yscale("log")
    ax.set_xticks(x, inputs)
    ax.grid(axis="x", visible=False)
    ax.set_ylabel("running time, ms (log scale)")
    ax.set_title("Figure 6: fasterAlgo with one idea switched off")
    ax.legend(fontsize=7, ncol=3, loc="upper center", bbox_to_anchor=(0.5, -0.12))
    fig.tight_layout()
    fig.savefig(FIGURES / "fig6_ablation.png")
    plt.close(fig)


def main():
    FIGURES.mkdir(exist_ok=True)
    fig_runtime_vs_n()
    fig_sigma()
    fig_planted()
    fig_bounded()
    fig_nearcube()
    fig_ablation()
    print(f"figures written to {FIGURES.relative_to(ROOT)}/")


if __name__ == "__main__":
    main()

