<template>
  <div class="max-w-5xl mx-auto space-y-8">
    <!-- 欢迎语 -->
    <div class="text-center py-6">
      <h1 class="text-3xl font-bold text-gray-800">🏠 家庭小管家</h1>
      <p class="text-gray-500 mt-2">选择一个模块开始使用</p>
    </div>

    <!-- 模块卡片网格 -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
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
        to="/todos"
        emoji="📝"
        title="待办事项"
        description="记录家庭待办，按优先级安排时间"
        color="purple"
      />
      <!-- 预留位（未来模块） -->
      <ModuleCard
        to="#"
        emoji="📝"
        title="错题归纳"
        description="统计易错知识点，按学科分类复习"
        color="orange"
        :disabled="true"
      />
      <ModuleCard
        to="#"
        emoji="💰"
        title="家庭收支"
        description="记录收入支出，制定家庭预算计划"
        color="blue"
        :disabled="true"
      />
      <ModuleCard
        to="#"
        emoji="📅"
        title="课表规划"
        description="每周课程安排与提醒"
        color="pink"
        :disabled="true"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import ModuleCard from '@/components/ModuleCard.vue'
// 不再需要 appStore 和 onMounted
</script>