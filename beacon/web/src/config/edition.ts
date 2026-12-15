// Build-time edition flag. Community is the safe default; opt-in builds may
// set VITE_EDITION explicitly.
export const EDITION = (import.meta.env.VITE_EDITION as string | undefined) || 'community'
export const isCommunity = EDITION === 'community'
