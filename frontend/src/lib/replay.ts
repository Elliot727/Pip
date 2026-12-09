import type { HistoryDetail, HistoryEvent, Play } from '$lib/api';
import { botWon, humanSideOf, humanWon, youOrBot } from '$lib/humanSide';
import {
  applyPlay,
  cloneBoard,
  encodeXGID,
  pipCount,
  startingBoard,
  type LocalBoard,
  type Side
} from '$lib/boardLogic';

export type ReplayFrame = {
  /** Index into detail.log.events (-1 = opening, before any event) */
  eventIndex: number;
  /** Step number among turn/pass events only (0 = start) */
  step: number;
  board: LocalBoard;
  dice: [number, number];
  side: Side | null;
  kind: 'start' | 'turn' | 'pass' | 'end' | 'cube';
  label: string;
  equity?: number;
  delta?: number;
  plays?: Play[];
  cubeValue?: number;
  cubeOwner?: string;
  match?: HistoryDetail['match'];
};

const CUBELESS_EQUITY = 'Cubeless equity is (2W−1)+(G−g)+(BG−bg).';

/** Shown when the log has no cube/match (gamelog is still v4). */
export const CUBE_EXPORT_IGNORED = 'Pip currently ignores cube fields in this export.';

type CubeMatchExport = {
  cubeValue?: number;
  cubeOwner?: string;
  match?: HistoryDetail['match'];
};

function cubeOwnerPhrase(owner?: string): string {
  if (owner === 'white') return 'on White';
  if (owner === 'black') return 'on Black';
  return 'centred';
}

/**
 * Cube and match line for copied history. v4 logs have neither field, so this
 * refuses the old "money game, no doubling cube" lie.
 */
export function formatCubeMatchExport(info: CubeMatchExport): string {
  const match = info.match && info.match.length > 0 ? info.match : undefined;
  const hasCube = info.cubeValue != null && info.cubeValue > 0;
  if (!match && !hasCube) {
    return `${CUBE_EXPORT_IGNORED} ${CUBELESS_EQUITY}`;
  }
  const bits: string[] = [];
  if (match) {
    let line = `${match.length}-point match ${match.scoreWhite}–${match.scoreBlack}`;
    if (match.crawford) line += ', Crawford';
    if (match.over) line += ', match over';
    else if (match.game != null) line += `, game ${match.game}`;
    bits.push(`${line}.`);
  } else {
    bits.push('Money game.');
  }
  if (hasCube) {
    bits.push(`Cube ${info.cubeValue}, ${cubeOwnerPhrase(info.cubeOwner)}.`);
  }
  bits.push(CUBELESS_EQUITY);
  return bits.join(' ');
}

/** One White cubeless-equity sample per replay frame (passes carry the last known value). */
export type EquitySeries = {
  values: number[];
  measured: boolean[];
  min: number;
  max: number;
  yMin: number;
  yMax: number;
  hasData: boolean;
};

/**
 * Build a plottable White cubeless-equity series from replay frames.
 * Missing samples (opening, passes, unanalysed turns) carry the last known value;
 * the opening starts at 0. Y-range always includes 0 and at least ±1.
 */
export function equitySeries(frames: ReplayFrame[]): EquitySeries {
  const n = frames.length;
  if (!n) {
    return { values: [], measured: [], min: 0, max: 0, yMin: -1, yMax: 1, hasData: false };
  }

  const values = new Array<number>(n);
  const measured = new Array<boolean>(n);
  let last = 0;
  let hasData = false;
  let min = 0;
  let max = 0;

  for (let i = 0; i < n; i++) {
    const eq = frames[i]?.equity;
    if (eq != null && Number.isFinite(eq)) {
      last = eq;
      measured[i] = true;
      hasData = true;
    } else {
      measured[i] = false;
    }
    values[i] = last;
    if (values[i] < min) min = values[i];
    if (values[i] > max) max = values[i];
  }

  const pad = Math.max(0.12, (max - min) * 0.1);
  return {
    values,
    measured,
    min,
    max,
    yMin: Math.min(-1, min - pad),
    yMax: Math.max(1, max + pad),
    hasData
  };
}

const KIND_TURN = 1;
const KIND_PASS = 2;
const KIND_END = 3;
const KIND_DOUBLE = 4;
const KIND_TAKE = 5;
const KIND_DROP = 6;
const KIND_NO_DOUBLE = 7;

export function isCubeKind(kind: number): boolean {
  return kind === KIND_DOUBLE || kind === KIND_TAKE || kind === KIND_DROP || kind === KIND_NO_DOUBLE;
}

export function cubeEventLabel(kind: number, cubeAction?: string): string {
  if (cubeAction) return cubeAction;
  if (kind === KIND_DOUBLE) return 'double';
  if (kind === KIND_TAKE) return 'take';
  if (kind === KIND_DROP) return 'drop';
  if (kind === KIND_NO_DOUBLE) return 'no double';
  return `k${kind}`;
}

function cubeOwnerName(owner?: number | string): string {
  if (owner === 1 || owner === 'white') return 'white';
  if (owner === 2 || owner === 'black') return 'black';
  return 'centre';
}

function sideOf(ev: HistoryEvent): Side {
  return ev.side === 2 ? 'black' : 'white';
}

function applyEvent(board: LocalBoard, ev: HistoryEvent): LocalBoard {
  if (ev.kind !== KIND_TURN || !ev.plays?.length) return board;
  const side = sideOf(ev);
  let b = board;
  for (const p of ev.plays) {
    b = applyPlay(b, p, side);
  }
  return b;
}

/**
 * Build every board snapshot for scrubbing: start + after each turn/pass (+ final end).
 */
export function buildReplayFrames(detail: HistoryDetail): ReplayFrame[] {
  const events = detail.log?.events ?? [];
  const frames: ReplayFrame[] = [];
  const human = humanSideOf(detail);

  let board = startingBoard();
  // Opening dice: if first side is white, openW/openB are their first roll combo in session header
  // For display at start we show opening dice when known
  const openDice: [number, number] =
    detail.first === 'black'
      ? [detail.openB || 0, detail.openW || 0]
      : [detail.openW || 0, detail.openB || 0];

  const hasCubeEvents = events.some((ev) => isCubeKind(ev.kind));
  let cubeValue = hasCubeEvents ? 1 : detail.cubeValue;
  let cubeOwner = hasCubeEvents ? 'centre' : detail.cubeOwner;
  const match = detail.match;

  const cubeMatch = () => ({ cubeValue, cubeOwner, match });

  frames.push({
    eventIndex: -1,
    step: 0,
    board: cloneBoard(board),
    dice: openDice[0] ? openDice : [0, 0],
    side: detail.first === 'black' ? 'black' : 'white',
    kind: 'start',
    label: 'Opening position',
    ...cubeMatch()
  });

  let step = 0;
  for (let i = 0; i < events.length; i++) {
    const ev = events[i];
    if (ev.kind === KIND_END) {
      frames.push({
        eventIndex: i,
        step: step + 1,
        board: cloneBoard(board),
        dice: [0, 0],
        side: null,
        kind: 'end',
        label: humanWon(ev.winner, human)
          ? 'You win'
          : ev.winner === 1 || ev.winner === 2
            ? 'Bot wins'
            : 'Game over',
        equity: ev.equityMilli != null ? ev.equityMilli / 1000 : detail.equity,
        ...cubeMatch()
      });
      continue;
    }

    if (isCubeKind(ev.kind)) {
      if (ev.cube && ev.cube > 0) cubeValue = ev.cube;
      if (ev.owner != null) cubeOwner = cubeOwnerName(ev.owner);
      step++;
      const side = sideOf(ev);
      const who = youOrBot(ev.side, human);
      const action = cubeEventLabel(ev.kind, ev.cubeAction);
      const best =
        ev.bestAction && ev.bestAction !== action ? ` · best ${ev.bestAction}` : '';
      frames.push({
        eventIndex: i,
        step,
        board: cloneBoard(board),
        dice: [0, 0],
        side,
        kind: 'cube',
        label: `${who} ${action}${best}`,
        ...cubeMatch()
      });
      continue;
    }

    if (ev.kind !== KIND_TURN && ev.kind !== KIND_PASS) continue;

    step++;
    const side = sideOf(ev);
    const dice: [number, number] = [ev.d1 ?? 0, ev.d2 ?? 0];
    board = applyEvent(board, ev);

    const who = youOrBot(ev.side, human);
    const plays =
      ev.kind === KIND_TURN && ev.plays?.length
        ? ev.plays.map((p) => `${p.from}→${p.to || 'off'}`).join(' ')
        : 'pass';

    frames.push({
      eventIndex: i,
      step,
      board: cloneBoard(board),
      dice,
      side,
      kind: ev.kind === KIND_PASS ? 'pass' : 'turn',
      label: `${who} ${dice[0]}–${dice[1]}: ${plays}`,
      equity: ev.equityMilli != null ? ev.equityMilli / 1000 : undefined,
      delta: ev.deltaMilli != null ? ev.deltaMilli / 1000 : undefined,
      plays: ev.plays,
      ...cubeMatch()
    });
  }

  return frames;
}

/** Plain-text move list for clipboard export. */
export function formatGameMoves(detail: HistoryDetail): string {
  const lines: string[] = [];
  const human = humanSideOf(detail);

  const winner = humanWon(detail.winner, human)
    ? 'you won'
    : botWon(detail.winner, human)
      ? 'bot won'
      : detail.status;

  lines.push(`Pip · vs ${detail.botName} · ${winner}`);
  lines.push(
    `id ${detail.id} · first ${detail.first} · open ${detail.openW}–${detail.openB} · ${detail.plyCount} plies`
  );
  lines.push(formatCubeMatchExport(detail));
  lines.push('');

  const events = detail.log?.events ?? [];
  let n = 0;

  for (const ev of events) {
    if (ev.kind === KIND_END) {
      const w = humanWon(ev.winner, human)
        ? 'You win'
        : ev.winner === 1 || ev.winner === 2
          ? 'Bot wins'
          : 'Game over';

      const equity =
        ev.equityMilli != null
          ? (ev.equityMilli / 1000).toFixed(2)
          : detail.equity != null
            ? Number(detail.equity).toFixed(2)
            : '—';

      lines.push(`— ${w} · eq ${equity}`);
      continue;
    }

    if (isCubeKind(ev.kind)) {
      n++;
      const who = youOrBot(ev.side, human);
      const action = cubeEventLabel(ev.kind, ev.cubeAction);
      const best =
        ev.bestAction && ev.bestAction !== action ? ` · best ${ev.bestAction}` : '';
      const loss = ev.decision ? ` · loss ${((ev.lossMilli ?? 0) / 1000).toFixed(3)}` : '';
      const face =
        ev.cube && ev.cube > 0
          ? ` · cube ${ev.cube}, ${cubeOwnerPhrase(cubeOwnerName(ev.owner))}`
          : '';
      lines.push(`${n}. ${who} ${action}${best}${loss}${face}`);
      continue;
    }

    if (ev.kind !== KIND_TURN && ev.kind !== KIND_PASS) continue;

    n++;

    const who = youOrBot(ev.side, human);
    const dice = `${ev.d1 ?? '?'}–${ev.d2 ?? '?'}`;

    const equity =
      ev.equityMilli != null
        ? (ev.equityMilli / 1000).toFixed(2)
        : '—';

    if (ev.kind === KIND_PASS) {
      lines.push(`${n}. ${who} ${dice}: pass · eq ${equity}`);
      continue;
    }

    const plays =
      ev.plays?.length
        ? ev.plays
          .map(
            (p) =>
              `${p.from === 0 ? 'bar' : p.from}→${p.to === 0 ? 'off' : p.to}`
          )
          .join(' ')
        : '—';

    const delta = ev.deltaMilli != null ? ` · swing ${(ev.deltaMilli / 1000).toFixed(3)}` : '';
    const loss = ev.candidates?.length && ev.decision ? ` · loss ${((ev.lossMilli ?? 0) / 1000).toFixed(3)}` : '';
    const luck = ev.candidates?.length ? ` · roll luck ${((ev.luckMilli ?? 0) / 1000).toFixed(3)}` : '';
    const wgb =
      ev.winMilli != null
        ? ` · W ${(ev.winMilli / 10).toFixed(0)}% G ${((ev.gammonMilli ?? 0) / 10).toFixed(0)}% BG ${((ev.bgMilli ?? 0) / 10).toFixed(0)}%`
        : '';
    lines.push(`${n}. ${who} ${dice}: ${plays} · eq ${equity}${delta}${loss}${luck}${wgb}`);
	if (ev.candidates?.length) {
		for (let i = 0; i < ev.candidates.length; i++) {
			const c = ev.candidates[i];
			const move = c.plays.map((p) => `${p.from || 'bar'}→${p.to || 'off'}`).join(' ');
			const cwgb =
				c.winMilli != null
					? ` · W ${(c.winMilli / 10).toFixed(0)}% G ${((c.gammonMilli ?? 0) / 10).toFixed(0)}% BG ${((c.bgMilli ?? 0) / 10).toFixed(0)}%`
					: '';
			lines.push(`   ${i + 1}. ${move} · eq ${(c.equityMilli / 1000).toFixed(3)} · loss ${(c.lossMilli / 1000).toFixed(3)}${cwgb}`);
		}
	}
  }

  return lines.join('\n');
}

function otherSide(side: Side): Side {
  return side === 'white' ? 'black' : 'white';
}

function sideName(side: Side): string {
  return side === 'white' ? 'White (you)' : 'Black (bot)';
}

/**
 * XGID of a replay frame. Dice are included only when they are still to be played
 * (opening roll); after a turn or pass the dice are spent and the other side is on roll.
 */
export function frameXGID(frame: ReplayFrame): string {
  let turn: Side = 'white';
  let dice: [number, number] | null = null;
  if (frame.kind === 'start' && frame.side) {
    turn = frame.side;
    dice = frame.dice[0] ? frame.dice : null;
  } else if (frame.kind === 'cube' && frame.side) {
    turn = frame.side;
  } else if (frame.side && (frame.kind === 'turn' || frame.kind === 'pass')) {
    turn = otherSide(frame.side);
  }
  return encodeXGID(frame.board, turn, dice, {
    cubeValue: frame.cubeValue,
    cubeOwner: frame.cubeOwner,
    match: frame.match
  });
}

/**
 * Plain text of one replay frame, for pasting into an AI.
 * Occupied points are spelled out. The last line is an XGID of that same position,
 * with dice included only when they are still to be played.
 */
export function formatPositionExport(frame: ReplayFrame, step: number, maxStep: number): string {
  const lines: string[] = [];
  lines.push(`Pip position · step ${step}/${maxStep} · ${frame.label}`);
  lines.push(formatCubeMatchExport(frame));
  lines.push('You are White. White moves toward point 1. Black (the bot) moves toward point 24.');
  lines.push('Only occupied points are listed.');
  lines.push('');

  if (frame.kind === 'start' && frame.side) {
    const dice = frame.dice[0] ? `${frame.dice[0]}–${frame.dice[1]}` : 'not rolled';
    lines.push(`${sideName(frame.side)} to play. Dice ${dice}.`);
  } else if (frame.kind === 'end') {
    lines.push(`${frame.label}. No side to play.`);
  } else if (frame.kind === 'cube' && frame.side) {
    lines.push(`${sideName(frame.side)} cube: ${frame.label}.`);
  } else if (frame.side && (frame.kind === 'turn' || frame.kind === 'pass')) {
    const next = otherSide(frame.side);
    const dice = `${frame.dice[0]}–${frame.dice[1]}`;
    const action = frame.kind === 'pass' ? 'passes' : 'moves';
    lines.push(`Board after ${sideName(frame.side)} ${action} with ${dice}. Those dice are spent. ${sideName(next)} to roll.`);
  }

  if (frame.equity != null) {
    const eq = frame.equity;
    lines.push(`Equity from White's view: ${eq >= 0 ? '+' : ''}${eq.toFixed(3)} (about −1 to +1).`);
  }

  lines.push('');
  lines.push('Points:');
  let any = false;
  for (let p = 24; p >= 1; p--) {
    const v = frame.board.points[p] ?? 0;
    if (!v) continue;
    any = true;
    const n = Math.abs(v);
    lines.push(`${p}: ${n} ${v > 0 ? 'White' : 'Black'}`);
  }
  if (!any) lines.push('(none)');

  lines.push('');
  lines.push(`Bar: White ${frame.board.barWhite}, Black ${frame.board.barBlack}`);
  lines.push(`Off: White ${frame.board.offWhite}, Black ${frame.board.offBlack}`);
  lines.push(`Pips: White ${pipCount(frame.board, 'white')}, Black ${pipCount(frame.board, 'black')}`);
  lines.push('');
  lines.push(frameXGID(frame));
  return lines.join('\n');
}
