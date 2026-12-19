import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import RoleManager from './index.vue'

const mocks = vi.hoisted(() => ({
    queryRole: vi.fn(),
    createRole: vi.fn(),
    queryResource: vi.fn(),
    openCreateRole: vi.fn(),
}))

vi.mock('@/api/account', () => ({
    queryRole: mocks.queryRole,
    createRole: mocks.createRole,
    queryResource: mocks.queryResource,
}))

vi.mock('@/hooks/useCommandComponent.ts', () => ({
    default: () => mocks.openCreateRole,
}))

vi.mock('@/components/Message/message', () => ({
    success: vi.fn(),
}))

vi.mock('vue-i18n', () => ({
    useI18n: () => ({
        t: (key: string, params?: Record<string, unknown>) => (params ? `${key}:${JSON.stringify(params)}` : key),
    }),
}))

const roles = [
    {
        id: 'role-1',
        name: 'ops',
        status: 1,
        created_at: '2026-12-18 18:40:40',
        resources: [
            { id: 'r1', name: '主机查询', path: '/api/v1/host/query', method: 'GET', status: 1 },
            { id: 'r2', name: '主机上报', path: '/api/v1/host/report', method: 'POST', status: 1 },
            { id: 'r3', name: '用户查询', path: '/api/v1/user/user_query', method: 'GET', status: 1 },
        ],
    },
    {
        id: 'role-2',
        name: 'viewer',
        status: 1,
        created_at: '2026-12-18 19:10:02',
        resources: [
            { id: 'r4', name: '容器列表', path: '/api/v1/container/list', method: 'GET', status: 1 },
        ],
    },
    {
        id: 'role-3',
        name: 'empty',
        status: 0,
        created_at: '2026-12-18 19:20:00',
        resources: [],
    },
]

function mountRole() {
    return mount(RoleManager, {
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

describe('role management', () => {
    beforeEach(() => {
        vi.clearAllMocks()
        mocks.queryRole.mockResolvedValue({ data: { data: roles, total: roles.length } })
    })

    it('collapses permissions by default and toggles them per role', async () => {
        const wrapper = mountRole()
        await vi.waitFor(() => expect(wrapper.findComponent({ name: 'ElTable' }).props('data')).toHaveLength(3))

        expect(wrapper.findAllComponents({ name: 'ElTree' })).toHaveLength(0)
        expect(wrapper.text()).toContain('account.rolePermissionSummary:{"groups":2,"total":3}')
        expect(wrapper.text()).toContain('account.rolePermissionSummary:{"groups":1,"total":1}')
        expect(wrapper.text()).toContain('account.rolePermissionNone')

        const toggles = wrapper.findAll('.am-role-permission__toggle')
        expect(toggles).toHaveLength(2)
        expect(toggles[0].attributes('aria-expanded')).toBe('false')
        expect(toggles[0].text()).toContain('account.rolePermissionExpand')

        await toggles[0].trigger('click')

        const trees = wrapper.findAllComponents({ name: 'ElTree' })
        expect(trees).toHaveLength(1)
        expect(trees[0].props('data')).toHaveLength(2)
        expect(wrapper.findAll('.am-role-permission__toggle')[0].attributes('aria-expanded')).toBe('true')
        expect(wrapper.findAll('.am-role-permission__toggle')[0].text()).toContain('account.rolePermissionCollapse')

        await wrapper.findAll('.am-role-permission__toggle')[1].trigger('click')
        expect(wrapper.findAllComponents({ name: 'ElTree' })).toHaveLength(2)

        await wrapper.findAll('.am-role-permission__toggle')[0].trigger('click')
        const remaining = wrapper.findAllComponents({ name: 'ElTree' })
        expect(remaining).toHaveLength(1)
        expect(remaining[0].props('data')[0].label).toBe('container')
    })
})
