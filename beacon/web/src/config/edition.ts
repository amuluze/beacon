// Build-time edition flag. Community is the safe default; Enterprise builds
// set VITE_EDITION=enterprise.
export const EDITION = (import.meta.env.VITE_EDITION as string | undefined) || 'community'
export const isCommunity = EDITION === 'community'
