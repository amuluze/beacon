import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import ApiManager from './index.vue'

const mocks = vi.hoisted(() => ({
    queryResource: vi.fn(),
    updateResourceStatus: vi.fn(),
    success: vi.fn(),
}))

vi.mock('@/api/account', () => ({
    queryResource: mocks.queryResource,
    updateResourceStatus: mocks.updateResourceStatus,
}))

vi.mock('@/components/Message/message', () => ({
    success: mocks.success,
}))

vi.mock('vue-i18n', () => ({
    useI18n: () => ({
        t: (key: string, params?: Record<string, unknown>) => (params ? `${key}:${JSON.stringify(params)}` : key),
    }),
}))

const enabledResource = {
    id: 'resource-1',
    name: '查询用户',
    path: '/api/v1/user/user_query',
    method: 'GET',
    status: 1,
}
const disabledResource = { ...enabledResource, status: 2 }

function queryResult(resources: typeof enabledResource[]) {
    return { data: { data: resources, total: resources.length } }
}

function mountApi() {
    return mount(ApiManager, {
        global: {
            mocks: {
                $t: (key: string, params?: Record<string, unknown>) => (params ? `${key}:${JSON.stringify(params)}` : key),
            },
            stubs: {
                'svg-icon': true,
            },
        },
    })
}

function actionButton(wrapper: VueWrapper, label: string) {
    return wrapper.findAll('button').find(button => button.text().includes(label))
}

describe('api management', () => {
    beforeEach(() => {
        vi.clearAllMocks()
        mocks.updateResourceStatus.mockResolvedValue({})
    })

    it('toggles interface permission status and refreshes the list after success', async () => {
        mocks.queryResource
            .mockResolvedValueOnce(queryResult([enabledResource]))
            .mockResolvedValueOnce(queryResult([disabledResource]))
            .mockResolvedValueOnce(queryResult([enabledResource]))

        const wrapper = mountApi()
        await vi.waitFor(() => expect(wrapper.findComponent({ name: 'ElTable' }).props('data')).toHaveLength(1))

        await actionButton(wrapper, 'account.disable')!.trigger('click')
        await flushPromises()

        expect(mocks.updateResourceStatus).toHaveBeenCalledWith({ id: 'resource-1', status: 2 })
        expect(mocks.success).toHaveBeenCalledWith('account.resourceDisableSuccess')
        expect(mocks.queryResource).toHaveBeenCalledTimes(2)
        expect(actionButton(wrapper, 'account.enable')).toBeTruthy()

        await actionButton(wrapper, 'account.enable')!.trigger('click')
        await flushPromises()

        expect(mocks.updateResourceStatus).toHaveBeenLastCalledWith({ id: 'resource-1', status: 1 })
        expect(mocks.success).toHaveBeenLastCalledWith('account.resourceEnableSuccess')
        expect(mocks.queryResource).toHaveBeenCalledTimes(3)
        expect(actionButton(wrapper, 'account.disable')).toBeTruthy()
    })

    it('keeps the current status when the update fails', async () => {
        mocks.queryResource.mockResolvedValue(queryResult([enabledResource]))
        mocks.updateResourceStatus.mockRejectedValueOnce(new Error('update failed'))

        const wrapper = mountApi()
        await vi.waitFor(() => expect(wrapper.findComponent({ name: 'ElTable' }).props('data')).toHaveLength(1))

        await actionButton(wrapper, 'account.disable')!.trigger('click')
        await flushPromises()

        expect(mocks.updateResourceStatus).toHaveBeenCalledWith({ id: 'resource-1', status: 2 })
        expect(mocks.success).not.toHaveBeenCalled()
        expect(mocks.queryResource).toHaveBeenCalledTimes(1)
        expect(actionButton(wrapper, 'account.disable')).toBeTruthy()
        expect(wrapper.findComponent({ name: 'ElTable' }).props('data')[0].status).toBe(1)
    })
})
