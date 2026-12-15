import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import PruneImage from './PruneImage.vue'

vi.mock('vue-i18n', () => ({
    useI18n: () => ({ t: (key: string) => key }),
}))

vi.mock('@/api/container', () => ({
    pruneImages: vi.fn(),
}))

const ConfirmDialogStub = {
    name: 'ConfirmDialog',
    props: ['visible', 'title', 'message', 'i18nPrefix', 'badge', 'confirmation', 'confirmType', 'confirmAction'],
    template: '<div class="confirm-dialog-stub"><slot /></div>',
}

describe('prune image dialog', () => {
    it('renders target, scope and recovery note from the draft inside the shared dialog', () => {
        const wrapper = mount(PruneImage, {
            props: { visible: true, title: 'image.pruneImage' },
            global: { stubs: { ConfirmDialog: ConfirmDialogStub } },
        })

        const text = wrapper.text()
        expect(text).toContain('image.pruneDesc')
        expect(text).toContain('image.pruneTarget')
        expect(text).toContain('image.pruneScope')
        expect(text).toContain('image.pruneScopeValue')
        expect(text).toContain('image.pruneNote')
    })

    it('keeps the confirm key primary and forwards prune-through-tunnel copy', () => {
        const wrapper = mount(PruneImage, {
            props: { visible: true, title: 'image.pruneImage' },
            global: { stubs: { ConfirmDialog: ConfirmDialogStub } },
        })

        const dialog = wrapper.findComponent(ConfirmDialogStub)
        expect(dialog.props('confirmType')).toBe('primary')
        expect(dialog.props('message')).toBeUndefined()
        expect(dialog.props('i18nPrefix')).toBe('image')
    })
})
