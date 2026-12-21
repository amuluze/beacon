import useStore from '@/store'
import { localizeBackendLabel } from '@/utils/backendLabels'

export function useBackendLabel() {
    const store = useStore()
    return (label: string) => localizeBackendLabel(label, store.app.language)
}
