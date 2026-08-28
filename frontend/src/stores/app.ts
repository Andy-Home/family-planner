import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getChildren, createChild } from '@/api/child'
import type { Child } from '@/types/child'

export const useAppStore = defineStore('app', () => {
    const children = ref<Child[]>([])
    const currentChild = ref<Child | null>(null)

    // 加载孩子列表
    const loadChildren = async () => {
        const data = await getChildren()
        children.value = data
        if (data.length > 0 && !currentChild.value) {
            currentChild.value = data[0]
        }
        // 如果当前孩子已被删除，重置为第一个
        if (currentChild.value && !data.some(c => c.ID === currentChild.value!.ID)) {
            currentChild.value = data.length > 0 ? data[0] : null
        }
    }

    // 切换当前孩子
    const setCurrentChild = (child: Child) => {
        currentChild.value = child
    }

    // 添加孩子
    const addChild = async (name: string) => {
        const newChild = await createChild(name)
        children.value.push(newChild)
        if (!currentChild.value) {
            currentChild.value = newChild
        }
        return newChild
    }

    return {
        children,
        currentChild,
        loadChildren,
        setCurrentChild,
        addChild,
    }
})