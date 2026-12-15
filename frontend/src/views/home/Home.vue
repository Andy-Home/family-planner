<template>
  <div class="max-w-5xl mx-auto space-y-8">
    <!-- 欢迎语 -->
    <div class="text-center py-6">
      <h1 class="text-3xl font-bold text-gray-800">🏠 家庭小管家</h1>
      <p class="text-gray-500 mt-2">选择一个模块开始使用</p>
    </div>

    <!-- 模块卡片网格 -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
      <template v-if="auth.user?.Role !== 'child'">
        <ModuleCard
          to="/courses"
          emoji="📚"
          title="课时管理"
          description="管理孩子的课外班课时、消费记录与花费统计"
          color="purple"
        />

        <ModuleCard
          to="/workouts"
          emoji="🏋️"
          title="运动管理"
          description="记录每日训练，追踪积分趋势与进阶历程"
          color="green"
        />

        <ModuleCard
          title="💰 家庭账本"
          description="记录家庭收支，管理家庭资产与负债。"
          emoji="💰"
          color="green"
          to="/finance"
        />
      </template>
      <ModuleCard
        to="/todos"
        emoji="📝"
        title="待办事项"
        description="记录家庭待办，按优先级安排时间"
        color="purple"
      />
      <ModuleCard
        to="/vocab"
        emoji="📖"
        title="✨ AI 悦读"
        description="结合你的墨墨背单词记录，使用 AI 生成专属的英语语境短文。"
        color="orange"
      />
      <ModuleCard to="/pet" emoji="📖" title="🐱 我的宠物" description="" color="orange" />
    </div>
  </div>
</template>

<script setup lang="ts">
import ModuleCard from '@/views/home/components/ModuleCard.vue'

import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
</script>
