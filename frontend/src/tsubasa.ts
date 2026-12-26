// Mirror pkg/tsubasa's release syntax. Build numbers are integers, not decimals.
export function tsubasaRelease(tag = '') {
  const match = /^v([1-9][0-9]{2,})\.(0[1-9]|[1-9][0-9]+)$/.exec(tag);
  const major = Number(match?.[1]);
  const build = Number(match?.[2]);
  const generation = major >= 300 && major <= 0x7fffffff && build <= 0x7fffffff ? major : 0;
  return {
    generation,
    autoObfs: generation > 312 || (generation === 312 && build >= 25),
    linkIP: generation > 310 || (generation === 310 && build >= 34),
  };
}

export type TsubasaRelease = ReturnType<typeof tsubasaRelease>;

// Populate every field (also resets values left in Ant's store after editing JSON).
export function tsubasaForm(values: Record<string, unknown> = {}) {
  const text = (value: unknown) => typeof value === 'string' ? value.trim() : '';
  const num = (value: unknown) => typeof value === 'number' ? value : 0;
  return {
    tunAddr: typeof values.tunAddr === 'string' ? values.tunAddr.trim() : '10.9.0.1/24',
    portEnd: num(values.portEnd),
    gateway: values.gateway !== false,
    streams: values.streams !== false,
    fec: values.fec !== false,
    harq: values.harq !== false,
    obfs: values.obfs !== false,
    maxRate: text(values.maxRate),
    idle: text(values.idle),
    tailRepair: values.tailRepair !== false,
    fecGen: num(values.fecGen) || null,
    fecMin: num(values.fecMin) || null,
    fecTarget: num(values.fecTarget) || null,
    paths: num(values.paths) || 1,
    reorderHold: text(values.reorderHold),
    tunAddr6: text(values.tunAddr6),
    clientToClient: values.clientToClient === true,
    reorderDepth: num(values.reorderDepth),
    connWindow: text(values.connWindow),
    control: values.control === true,
    streamsUdp: values.streamsUdp === true,
    look: text(values.look),
    lookName: text(values.lookName),
  };
}

// Filter on submission and form-to-JSON preview, not when switching nodes.
export function tsubasaSettings(values: ReturnType<typeof tsubasaForm> | undefined, release: TsubasaRelease) {
  const s = tsubasaForm(values);
  const quic = release.autoObfs && s.look === 'quic';
  return {
    tunAddr: s.tunAddr, portEnd: s.portEnd, gateway: s.gateway,
    streams: s.streams, fec: s.fec, harq: s.harq, obfs: !quic && s.obfs,
    maxRate: s.streams ? s.maxRate : '',
    ...(s.idle && { idle: s.idle }),
    ...(s.streams && !s.tailRepair && { tailRepair: false }),
    ...(s.fec && s.fecGen && { fecGen: s.fecGen }),
    ...(s.fec && s.fecMin && { fecMin: s.fecMin }),
    ...(s.fec && s.fecTarget && { fecTarget: s.fecTarget }),
    ...(s.paths > 1 && { paths: s.paths }),
    ...(s.reorderHold && { reorderHold: s.reorderHold }),
    ...(release.generation >= 300 && { tunAddr6: s.tunAddr6, clientToClient: s.clientToClient }),
    ...(release.generation >= 310 && {
      reorderDepth: s.reorderDepth, connWindow: s.streams ? s.connWindow : '', control: s.control,
    }),
    ...(release.autoObfs && s.streams && s.streamsUdp && { streamsUdp: true }),
    ...(quic && { look: s.look, lookName: s.lookName }),
  };
}
