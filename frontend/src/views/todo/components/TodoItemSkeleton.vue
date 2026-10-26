<template>
  <div class="animate-pulse flex items-start gap-3 p-3 rounded-xl border border-gray-100 bg-white">
    <!-- 复选框占位 -->
    <div class="w-5 h-5 rounded-md bg-gray-200 flex-shrink-0 mt-0.5"></div>
    <!-- 优先级色条占位 -->
    <div class="w-1 rounded-full bg-gray-200 self-stretch mt-0.5 mb-0.5"></div>
    <!-- 内容区 -->
    <div class="flex-1 space-y-2">
      <div class="h-4 bg-gray-200 rounded w-3/4"></div>
      <div class="h-3 bg-gray-100 rounded w-1/2"></div>
    </div>
    <!-- 右侧元信息 -->
    <div class="space-y-1.5 flex-shrink-0">
      <div class="h-4 bg-gray-200 rounded w-12 ml-auto"></div>
      <div class="h-3 bg-gray-100 rounded w-8 ml-auto"></div>
    </div>
  </div>
</template>