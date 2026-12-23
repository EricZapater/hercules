type ResetFn = () => void

const resetters = new Set<ResetFn>()

export function registerStoreReset(resetFn: ResetFn): void {
  resetters.add(resetFn)
}

export function resetAllDomainStores(): void {
  for (const fn of resetters) {
    fn()
  }
}
