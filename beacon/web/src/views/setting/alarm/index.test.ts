import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AlarmSettings from './index.vue'

const mocks = vi.hoisted(() => ({
    command: vi.fn(),
    queryAlarmMessageSetting: vi.fn(),
    queryAlarmThreshold: vi.fn(),
    queryDingTalk: vi.fn(),
    updateDingTalk: vi.fn(),
    queryFeishu: vi.fn(),
    updateFeishu: vi.fn(),
    testFeishu: vi.fn(),
    queryWeCom: vi.fn(),
    updateWeCom: vi.fn(),
    testWeCom: vi.fn(),
    queryMail: vi.fn(),
    testDingTalk: vi.fn(),
    testMail: vi.fn(),
}))

vi.mock('@/api/alarm', () => ({
    queryAlarmMessageSetting: mocks.queryAlarmMessageSetting,
    queryAlarmThreshold: mocks.queryAlarmThreshold,
}))
vi.mock('@/api/dingtalk', () => ({
    queryDingTalk: mocks.queryDingTalk,
    updateDingTalk: mocks.updateDingTalk,
    testDingTalk: mocks.testDingTalk,
}))
vi.mock('@/api/feishu', () => ({
    queryFeishu: mocks.queryFeishu,
    updateFeishu: mocks.updateFeishu,
    testFeishu: mocks.testFeishu,
}))
vi.mock('@/api/wecom', () => ({
    queryWeCom: mocks.queryWeCom,
    updateWeCom: mocks.updateWeCom,
    testWeCom: mocks.testWeCom,
}))
vi.mock('@/api/mail', () => ({
    queryMail: mocks.queryMail,
    testMail: mocks.testMail,
}))
vi.mock('@/components/Message/message.ts', () => ({
    info: vi.fn(),
    warning: vi.fn(),
}))
vi.mock('@/hooks/useCommandComponent.ts', () => ({
    default: () => mocks.command,
}))
vi.mock('@/store', () => ({
    default: () => ({ app: { language: 'zh' } }),
}))
vi.mock('vue-i18n', () => ({
    useI18n: () => ({ t: (key: string) => key }),
}))

const stubs = {
    'el-button': {
        props: ['disabled', 'loading'],
        emits: ['click'],
        template: '<button type="button" :disabled="disabled || loading" @click="$emit(\'click\')"><slot /></button>',
    },
    'el-input': {
        props: ['modelValue'],
        emits: ['update:modelValue'],
        template: '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)">',
    },
    'el-tag': { template: '<span><slot /></span>' },
}

function dingTalkSetting(mask: string, plainWebhook: string) {
    return {
        id: 1,
        enabled: true,
        webhook_masked: mask,
        webhook_configured: true,
        secret_configured: true,
        at_all: false,
        // 防御性回归：即使运行期响应意外携带额外明文字段，页面也不得消费或渲染它。
        webhook: plainWebhook,
    }
}

function mountAlarmSettings() {
    return mount(AlarmSettings, {
        global: { stubs },
    })
}

describe('alarm settings DingTalk credential display', () => {
    beforeEach(() => {
        Object.values(mocks).forEach(mock => mock.mockReset())
        mocks.queryMail.mockResolvedValue({
            data: { id: 1, server: 'smtp.example.com', port: 465, sender: 'ops@example.com', receiver: 'team@example.com' },
        })
        mocks.queryAlarmMessageSetting.mockResolvedValue({ data: { message_title: 'Beacon 主机告警' } })
        mocks.queryAlarmThreshold.mockResolvedValue({ data: { data: [] } })
        mocks.queryDingTalk.mockResolvedValue({
            data: { id: 0, enabled: false, webhook_masked: '', webhook_configured: false, secret_configured: false, at_all: false },
        })
        mocks.queryFeishu.mockResolvedValue({
            data: { id: 0, enabled: false, webhook_masked: '', webhook_configured: false, secret_configured: false },
        })
        mocks.queryWeCom.mockResolvedValue({
            data: { id: 0, enabled: false, webhook_masked: '', webhook_configured: false, at_all: false },
        })
    })

    it('renders only the masked Webhook and refreshes the mask after saving', async () => {
        const firstPlainWebhook = 'https://oapi.dingtalk.com/robot/send?access_token=first-plain-token'
        const nextPlainWebhook = 'https://oapi.dingtalk.com/robot/send?access_token=next-plain-token'
        const firstMask = 'https://oapi.dingtalk.com/robot/send?access_token=****oken'
        const nextMask = 'https://oapi.dingtalk.com/robot/send?access_token=****next'
        mocks.queryDingTalk
            .mockResolvedValueOnce({ data: dingTalkSetting(firstMask, firstPlainWebhook) })
            .mockResolvedValueOnce({ data: dingTalkSetting(nextMask, nextPlainWebhook) })

        const wrapper = mountAlarmSettings()
        await flushPromises()

        const mask = wrapper.get('[data-testid="dingtalk-webhook-mask"]')
        expect(mask.text()).toBe(firstMask)
        expect(wrapper.html()).not.toContain(firstPlainWebhook)

        // 内联表单：输入新 Webhook 并保存（留空即保留语义的对面路径），
        // 保存成功后重新拉取配置刷新遮罩。
        await wrapper.get('[data-testid="dingtalk-webhook-input"]').setValue(nextPlainWebhook)
        await wrapper.get('[data-testid="dingtalk-save"]').trigger('click')
        await flushPromises()

        expect(mocks.updateDingTalk).toHaveBeenCalledTimes(1)
        expect(mocks.updateDingTalk).toHaveBeenCalledWith(expect.objectContaining({ webhook: nextPlainWebhook }))
        expect(mask.text()).toBe(nextMask)
        expect(wrapper.html()).not.toContain(nextPlainWebhook)
        expect(mocks.queryDingTalk).toHaveBeenCalledTimes(2)
    })

    it('renders the disk threshold together with its duration window', async () => {
        const wrapper = mountAlarmSettings()
        await flushPromises()

        // 磁盘阈值文案必须与 CPU/内存一致地展示连续时长，不能只显示百分比。
        const diskRow = wrapper.findAll('.settings-threshold').find(row => row.text().includes('setting.diskAlarmThreshold'))
        expect(diskRow?.text()).toContain('setting.diskUsage 2 setting.over 80%')
    })

    it('blocks the mail test when no receiver is entered', async () => {
        mocks.queryMail.mockResolvedValue({
            data: { id: 1, server: '', port: 465, sender: '', receiver: '' },
        })
        const wrapper = mountAlarmSettings()
        await flushPromises()

        const mailCard = wrapper.findAll('article.settings-card').find(card => card.text().includes('setting.mailServerSetting'))
        const testButton = mailCard?.findAll('button').find(button => button.text() === 'setting.test')
        await testButton?.trigger('click')
        await flushPromises()

        // 空收信人由前端拦截，不再把服务端的英文校验信息暴露给用户。
        expect(mocks.testMail).not.toHaveBeenCalled()
    })

    it('switches robot channel tabs and saves the Feishu form', async () => {
        mocks.queryFeishu.mockResolvedValue({
            data: { id: 1, enabled: false, webhook_masked: 'https://open.feishu.cn/open-apis/bot/v2/hook/****ook', webhook_configured: true, secret_configured: false },
        })
        const wrapper = mountAlarmSettings()
        await flushPromises()

        // 默认只挂载钉钉面板，其余渠道按 Tab 切换后才渲染。
        expect(wrapper.find('[data-testid="channel-panel-dingtalk"]').exists()).toBe(true)
        expect(wrapper.find('[data-testid="dingtalk-webhook-input"]').exists()).toBe(true)
        expect(wrapper.find('[data-testid="feishu-webhook-input"]').exists()).toBe(false)
        expect(wrapper.find('[data-testid="wecom-webhook-input"]').exists()).toBe(false)

        await wrapper.get('[data-testid="channel-tab-feishu"]').trigger('click')

        expect(wrapper.get('[data-testid="channel-tab-feishu"]').attributes('aria-selected')).toBe('true')
        expect(wrapper.find('[data-testid="channel-panel-feishu"]').exists()).toBe(true)
        expect(wrapper.find('[data-testid="dingtalk-webhook-input"]').exists()).toBe(false)

        // 只保存飞书表单：不触发钉钉/企业微信的保存请求。
        const feishuInput = wrapper.get('[data-testid="feishu-webhook-input"]')
        await feishuInput.setValue('https://open.feishu.cn/open-apis/bot/v2/hook/new-hook-id')
        await wrapper.get('[data-testid="feishu-save"]').trigger('click')
        await flushPromises()

        expect(mocks.updateFeishu).toHaveBeenCalledTimes(1)
        expect(mocks.updateDingTalk).not.toHaveBeenCalled()
        expect(mocks.updateWeCom).not.toHaveBeenCalled()
        expect(mocks.updateFeishu).toHaveBeenCalledWith(expect.objectContaining({
            enabled: false,
            webhook: 'https://open.feishu.cn/open-apis/bot/v2/hook/new-hook-id',
        }))
    })

    it('blocks enabling the WeCom channel without a webhook', async () => {
        const wrapper = mountAlarmSettings()
        await flushPromises()

        await wrapper.get('[data-testid="channel-tab-wecom"]').trigger('click')

        // 未配置 Webhook 时启用开关 + 直接保存：前端拦截且不发起请求。
        await wrapper.get('[data-testid="wecom-enabled"]').trigger('click')
        await wrapper.get('[data-testid="wecom-save"]').trigger('click')
        await flushPromises()

        expect(mocks.updateWeCom).not.toHaveBeenCalled()
    })

    it('disables the mail test button and ignores duplicate clicks while testing', async () => {
        const wrapper = mountAlarmSettings()
        await flushPromises()

        const { promise, resolve: resolveTest } = Promise.withResolvers<unknown>()
        mocks.testMail.mockReturnValue(promise)

        const testButton = wrapper.get('[data-testid="mail-test"]')
        await testButton.trigger('click')
        await flushPromises()

        expect(testButton.attributes('disabled')).toBeDefined()
        expect(mocks.testMail).toHaveBeenCalledWith({ receiver: 'team@example.com' })

        await testButton.trigger('click')
        expect(mocks.testMail).toHaveBeenCalledTimes(1)

        resolveTest({})
        await flushPromises()
        expect(testButton.attributes('disabled')).toBeUndefined()
    })
})
