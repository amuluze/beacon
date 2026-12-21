/**
 * @Author     : Amu
 * @Date       : 2024/3/24 17:18
 * @Description:
 */

import type { AppState } from '@/interface/store'
import { getBrowserLanguage } from '@/utils'
import { defineStore } from 'pinia'

export const useAppStore = defineStore('app', {
    state: (): AppState => ({
        language: getBrowserLanguage(),
    }),
    getters: {},
    actions: {
        setLanguage(language: string) {
            this.language = language
        },
    },
    persist: true,
})
