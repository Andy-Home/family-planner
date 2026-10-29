<template>
  <div class="w-full max-w-4xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link
        to="/"
        class="hover:text-purple-600"
      >
        🏠 首页
      </router-link>
      <span>/</span>
      <router-link
        to="/todos"
        class="hover:text-purple-600"
      >
        📝 待办事项
      </router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">⚙️ 奖励设置</span>
    </div>

    <div class="grid grid-cols-3 gap-3">
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
        <div class="text-2xl font-bold text-purple-600">
          {{ stats.fragmentTypes }}
        </div>
        <div class="text-xs text-gray-500 mt-1">
          碎片类型
        </div>
      </div>
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
        <div class="text-2xl font-bold text-blue-600">
          {{ stats.fragmentRules }}
        </div>
        <div class="text-xs text-gray-500 mt-1">
          碎片规则
        </div>
      </div>
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
        <div class="text-2xl font-bold text-pink-600">
          {{ stats.redemptionRules }}
        </div>
        <div class="text-xs text-gray-500 mt-1">
          兑换规则
        </div>
      </div>
    </div>

    <!-- 积分默认值 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <h2 class="text-lg font-bold mb-3">
        🏆 积分设置
      </h2>
      <div class="flex items-center gap-3">
        <span class="text-sm text-gray-600">普通待办默认积分</span>
        <input
          v-model.number="defaultPoints"
          type="number"
          min="0"
          class="w-24 rounded-xl border-gray-200 p-2 text-sm text-center"
        >
        <button
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700"
          @click="saveDefaultPoints"
        >
          保存
        </button>
      </div>
    </div>

    <!-- 碎片类型 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-lg font-bold">
          💎 碎片类型
        </h2>
        <div class="flex gap-2">
          <button
            class="px-3 py-1.5 rounded-lg bg-purple-50 text-purple-600 text-sm font-medium hover:bg-purple-100"
            @click="openAwardModal"
          >
            🎁 发放
          </button>
          <button
            class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700"
            @click="openTypeModal()"
          >
            ➕ 新建碎片
          </button>
        </div>
      </div>
      <div
        v-if="fragmentTypes.length === 0"
        class="text-center py-6 text-gray-400 text-sm"
      >
        暂无碎片类型
      </div>
      <div
        v-else
        class="space-y-2"
      >
        <div
          v-for="t in fragmentTypes"
          :key="t.ID"
          class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl"
        >
          <div
            class="w-10 h-10 rounded-full flex items-center justify-center overflow-hidden flex-shrink-0"
            :style="t.IconURL ? {} : { backgroundColor: (t.Color || '#7c3aed') + '20' }"
          >
            <RewardIcon
              :image-url="t.IconURL"
              :emoji="t.Icon"
              size="md"
            />
          </div>
          <div class="flex-1">
            <div class="font-medium">
              {{ t.Name }}
            </div>
          </div>
          <button
            class="text-xs text-purple-600 hover:text-purple-800 px-2"
            @click="openTypeModal(t)"
          >
            ✏️
          </button>
          <button
            class="text-xs text-red-500 hover:text-red-700 px-2"
            @click="deleteType(t)"
          >
            🗑️
          </button>
        </div>
      </div>
    </div>

    <!-- 碎片规则 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-lg font-bold">
          📜 碎片规则
        </h2>
        <button
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700"
          @click="openRuleModal()"
        >
          ➕ 新建规则
        </button>
      </div>
      <div
        v-if="fragmentRules.length === 0"
        class="text-center py-6 text-gray-400 text-sm"
      >
        暂无规则，配置后完成任务时会自动掉落碎片
      </div>
      <div
        v-else
        class="space-y-2"
      >
        <div
          v-for="r in fragmentRules"
          :key="r.ID"
          class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl"
        >
          <div class="flex-1 min-w-0">
            <div class="text-sm flex items-center gap-1.5 flex-wrap">
              <!-- 任务模板名 -->
              <span class="font-medium">{{ getTemplateTitle(r.TodoTemplateID) }}</span>
              <!-- 箭头 -->
              <span class="text-gray-400">→</span>
              <!-- 碎片图标 + 碎片名 × 数量 -->
              <span class="inline-flex items-center gap-1 text-purple-600 font-semibold">
                <RewardIcon
                  :image-url="getTypeById(r.FragmentTypeID)?.IconURL"
                  :emoji="getTypeById(r.FragmentTypeID)?.Icon"
                  size="xs"
                />
                <span>{{ getTypeName(r.FragmentTypeID) }}</span>
                <span class="text-gray-400 font-normal">×</span>
                <span>{{ r.AmountPerCompletion }}</span>
              </span>
            </div>
          </div>

          <button
            class="text-xs text-purple-600 hover:text-purple-800 px-2"
            @click="openRuleModal(r)"
          >
            ✏️
          </button>
          <button
            class="text-xs text-red-500 hover:text-red-700 px-2"
            @click="deleteRule(r)"
          >
            🗑️
          </button>
        </div>
      </div>
    </div>

    <!-- 兑换规则 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-lg font-bold">
          🎁 兑换规则
        </h2>
        <div class="flex gap-2">
          <button
            class="px-3 py-1.5 rounded-lg bg-purple-50 text-purple-600 text-sm font-medium hover:bg-purple-100"
            @click="openAwardCreditModal"
          >
            🎫 发券
          </button>
          <button
            class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700"
            @click="openRedemptionModal()"
          >
            ➕ 新建兑换
          </button>
        </div>
      </div>
      <div
        v-if="redemptionRules.length === 0"
        class="text-center py-6 text-gray-400 text-sm"
      >
        暂无兑换规则
      </div>
      <div
        v-else
        class="space-y-2"
      >
        <div
          v-for="r in redemptionRules"
          :key="r.ID"
          class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl"
        >
          <!-- 券图片 -->
          <div
            class="w-10 h-10 rounded-lg flex items-center justify-center overflow-hidden flex-shrink-0 bg-orange-50"
          >
            <RewardIcon
              :image-url="r.RewardImage"
              emoji="🎫"
              size="md"
            />
          </div>

          <div class="flex-1 min-w-0">
            <div class="text-sm">
              <span class="font-medium">{{ r.RewardName }}</span>
              <span class="text-gray-400 mx-2">·</span>
              <!-- 碎片图标 + 名字 -->
              <span class="inline-flex items-center gap-1 text-purple-600">
                <RewardIcon
                  :image-url="getTypeById(r.FragmentTypeID)?.IconURL"
                  :emoji="getTypeById(r.FragmentTypeID)?.Icon"
                  size="xs"
                />
                {{ getTypeName(r.FragmentTypeID) }}
              </span>
            </div>
            <div class="text-xs text-gray-500 mt-0.5">
              {{ formatTiers(r.Tiers) }}
            </div>
          </div>
          <button
            class="text-xs text-purple-600 px-2"
            @click="openRedemptionModal(r)"
          >
            ✏️
          </button>
          <button
            class="text-xs text-red-500 px-2"
            @click="deleteRedemption(r)"
          >
            🗑️
          </button>
        </div>
      </div>
    </div>

    <!-- 兑换规则弹窗 -->
    <Modal
      v-model="showRedemptionModal"
      :title="editingRedemption ? '编辑兑换规则' : '新建兑换规则'"
      @confirm="saveRedemption"
    >
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">碎片类型</label>
          <select
            v-model.number="redemptionForm.FragmentTypeID"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option :value="0">
              请选择
            </option>
            <option
              v-for="t in fragmentTypes"
              :key="t.ID"
              :value="t.ID"
            >
              {{ t.Icon }} {{ t.Name }}
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">奖励名称</label>
          <input
            v-model="redemptionForm.RewardName"
            type="text"
            placeholder="如：奶茶券"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">券图片（可选）</label>
          <div class="flex items-center gap-3">
            <div
              class="w-16 h-16 rounded-xl flex items-center justify-center overflow-hidden flex-shrink-0 border-2 border-dashed border-gray-200 bg-orange-50"
            >
              <RewardIcon
                :image-url="redemptionForm.RewardImage"
                emoji="🎫"
                size="lg"
              />
            </div>
            <div class="flex-1 space-y-2">
              <button
                type="button"
                :disabled="uploadingRuleImage"
                class="w-full py-2 rounded-lg bg-gray-100 text-gray-700 text-sm hover:bg-gray-200 transition disabled:opacity-50"
                @click="triggerRuleImageUpload"
              >
                {{ uploadingRuleImage ? '上传中...' : '📷 上传券图片' }}
              </button>
              <button
                v-if="redemptionForm.RewardImage"
                type="button"
                class="text-xs text-red-500 hover:text-red-700"
                @click="redemptionForm.RewardImage = ''"
              >
                移除图片
              </button>
            </div>
          </div>
          <input
            ref="ruleImageInputRef"
            type="file"
            class="hidden"
            accept="image/png,image/jpeg,image/gif,image/webp,image/svg+xml"
            @change="handleRuleImageChange"
          >
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">阶梯（碎片数 → 券张数）</label>
          <div
            v-for="(tier, idx) in redemptionForm.Tiers"
            :key="idx"
            class="flex items-center gap-2 mb-2"
          >
            <input
              v-model.number="tier.cost"
              type="number"
              min="1"
              class="w-20 rounded-lg border-gray-200 p-2 text-sm text-center"
            >
            <span class="text-gray-400">个换</span>
            <input
              v-model.number="tier.amount"
              type="number"
              min="1"
              class="w-20 rounded-lg border-gray-200 p-2 text-sm text-center"
            >
            <span class="text-gray-400">张</span>
            <button
              class="text-red-400 text-sm ml-auto"
              @click="redemptionForm.Tiers.splice(idx, 1)"
            >
              🗑️
            </button>
          </div>
          <button
            class="text-purple-600 text-sm font-medium"
            @click="redemptionForm.Tiers.push({ cost: 1, amount: 1 })"
          >
            + 添加档位
          </button>
        </div>
      </div>
    </Modal>

    <!-- 碎片类型弹窗 -->
    <Modal
      v-model="showTypeModal"
      :title="editingType ? '编辑碎片' : '新建碎片'"
      @confirm="saveType"
    >
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">名称</label>
          <input
            v-model="typeForm.Name"
            type="text"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>

        <!-- 图标 -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">图标</label>
          <div class="flex items-center gap-3">
            <!-- 预览 -->
            <div
              class="w-16 h-16 rounded-xl flex items-center justify-center overflow-hidden flex-shrink-0 border-2 border-dashed border-gray-200"
              :style="
                typeForm.IconURL ? {} : { backgroundColor: (typeForm.Color || '#7c3aed') + '15' }
              "
            >
              <RewardIcon
                :image-url="typeForm.IconURL"
                :emoji="typeForm.Icon"
                size="lg"
              />
            </div>

            <div class="flex-1 space-y-2">
              <button
                type="button"
                :disabled="uploadingTypeImage"
                class="w-full py-2 rounded-lg bg-gray-100 text-gray-700 text-sm hover:bg-gray-200 transition disabled:opacity-50"
                @click="triggerTypeImageUpload"
              >
                {{ uploadingTypeImage ? '上传中...' : '📷 上传图片' }}
              </button>
              <div class="flex items-center gap-2">
                <span class="text-xs text-gray-400">或 emoji：</span>
                <input
                  v-model="typeForm.Icon"
                  type="text"
                  maxlength="4"
                  class="w-16 rounded-lg border-gray-200 p-1.5 text-sm text-center"
                  placeholder="💎"
                >
                <button
                  v-if="typeForm.IconURL"
                  type="button"
                  class="text-xs text-red-500 hover:text-red-700"
                  @click="typeForm.IconURL = ''"
                >
                  移除图片
                </button>
              </div>
            </div>
          </div>
          <input
            ref="typeImageInputRef"
            type="file"
            class="hidden"
            accept="image/png,image/jpeg,image/gif,image/webp,image/svg+xml"
            @change="handleTypeImageChange"
          >
          <p class="text-xs text-gray-400 mt-1.5">
            推荐使用 256×256 透明背景的 PNG 或 SVG
          </p>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">颜色</label>
          <input
            v-model="typeForm.Color"
            type="color"
            class="w-full h-[42px] rounded-xl border-gray-200 p-1 cursor-pointer"
          >
        </div>
      </div>
    </Modal>

    <!-- 碎片规则弹窗 -->
    <Modal
      v-model="showRuleModal"
      :title="editingRule ? '编辑规则' : '新建规则'"
      @confirm="saveRule"
    >
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">任务模板</label>
          <select
            v-model.number="ruleForm.TodoTemplateID"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option :value="0">
              请选择
            </option>
            <option
              v-for="t in templates"
              :key="t.ID"
              :value="t.ID"
            >
              {{ t.Title }}
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">碎片类型</label>
          <select
            v-model.number="ruleForm.FragmentTypeID"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option :value="0">
              请选择
            </option>
            <option
              v-for="t in fragmentTypes"
              :key="t.ID"
              :value="t.ID"
            >
              {{ t.Icon }} {{ t.Name }}
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">每次完成掉落</label>
          <input
            v-model.number="ruleForm.AmountPerCompletion"
            type="number"
            min="1"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>
      </div>
    </Modal>

    <!-- 发放碎片弹窗 -->
    <Modal
      v-model="showAwardModal"
      title="🎁 手动发放碎片"
      @confirm="handleAward"
    >
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            给孩子 <span class="text-red-500">*</span>
          </label>
          <select
            v-model.number="awardForm.ChildUserID"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option :value="0">
              请选择
            </option>
            <option
              v-for="u in childUsers"
              :key="u.ID"
              :value="u.ID"
            >
              {{ u.DisplayName }}
            </option>
          </select>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            碎片类型 <span class="text-red-500">*</span>
          </label>
          <select
            v-model.number="awardForm.FragmentTypeID"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option :value="0">
              请选择
            </option>
            <option
              v-for="t in fragmentTypes"
              :key="t.ID"
              :value="t.ID"
            >
              {{ t.Icon }} {{ t.Name }}
            </option>
          </select>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            数量 <span class="text-red-500">*</span>
          </label>
          <input
            v-model.number="awardForm.Amount"
            type="number"
            min="1"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">备注</label>
          <input
            v-model="awardForm.Note"
            type="text"
            placeholder="例如：周末表现好"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>
      </div>
    </Modal>

    <Modal
      v-model="showAwardCreditModal"
      title="🎫 手动发券"
      @confirm="handleAwardCredit"
    >
      <div class="space-y-3">
        <!-- 给孩子 -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            给孩子 <span class="text-red-500">*</span>
          </label>
          <select
            v-model.number="awardCreditForm.ChildUserID"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option :value="0">
              请选择
            </option>
            <option
              v-for="u in childUsers"
              :key="u.ID"
              :value="u.ID"
            >
              {{ u.DisplayName }}
            </option>
          </select>
        </div>

        <!-- 券类型 -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            券类型 <span class="text-red-500">*</span>
          </label>
          <select
            v-model.number="awardCreditForm.RuleID"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option :value="0">
              ➕ 自定义券
            </option>
            <option
              v-for="r in redemptionRules.filter((r) => r.Active)"
              :key="r.ID"
              :value="r.ID"
            >
              {{ r.RewardName }}
            </option>
          </select>
        </div>

        <!-- 自定义券的字段（RuleID = 0 时显示） -->
        <template v-if="awardCreditForm.RuleID === 0">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              券名 <span class="text-red-500">*</span>
            </label>
            <input
              v-model="awardCreditForm.RewardName"
              type="text"
              placeholder="如：游乐场券"
              class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            >
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">券图片（可选）</label>
            <div class="flex items-center gap-3">
              <div
                class="w-16 h-16 rounded-xl flex items-center justify-center overflow-hidden flex-shrink-0 border-2 border-dashed border-gray-200 bg-orange-50"
              >
                <RewardIcon
                  :image-url="awardCreditForm.RewardImage"
                  emoji="🎫"
                  size="lg"
                />
              </div>
              <div class="flex-1 space-y-2">
                <button
                  type="button"
                  :disabled="uploadingAwardCreditImage"
                  class="w-full py-2 rounded-lg bg-gray-100 text-gray-700 text-sm hover:bg-gray-200 transition disabled:opacity-50"
                  @click="triggerAwardCreditImageUpload"
                >
                  {{ uploadingAwardCreditImage ? '上传中...' : '📷 上传图片' }}
                </button>
                <button
                  v-if="awardCreditForm.RewardImage"
                  type="button"
                  class="text-xs text-red-500 hover:text-red-700"
                  @click="awardCreditForm.RewardImage = ''"
                >
                  移除图片
                </button>
              </div>
            </div>
            <input
              ref="awardCreditImageInputRef"
              type="file"
              class="hidden"
              accept="image/png,image/jpeg,image/gif,image/webp,image/svg+xml"
              @change="handleAwardCreditImageChange"
            >
          </div>
        </template>

        <!-- 如果从规则选，显示预览 -->
        <div
          v-else
          class="flex items-center gap-3 p-3 bg-gray-50 rounded-xl"
        >
          <div
            class="w-12 h-12 rounded-lg flex items-center justify-center overflow-hidden flex-shrink-0 bg-orange-50"
          >
            <RewardIcon
              :image-url="getRuleById(awardCreditForm.RuleID)?.RewardImage"
              emoji="🎫"
              size="lg"
            />
          </div>
          <div class="flex-1">
            <div class="text-sm font-medium">
              {{ getRuleById(awardCreditForm.RuleID)?.RewardName }}
            </div>
            <div class="text-xs text-gray-400">
              {{ formatTiers(getRuleById(awardCreditForm.RuleID)?.Tiers || '[]') }}
            </div>
          </div>
        </div>

        <!-- 数量 -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            数量 <span class="text-red-500">*</span>
          </label>
          <input
            v-model.number="awardCreditForm.Count"
            type="number"
            min="1"
            max="50"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>

        <!-- 备注 -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">备注</label>
          <input
            v-model="awardCreditForm.Note"
            type="text"
            placeholder="例如：周末奖励"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>
      </div>
    </Modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import RewardIcon from '@/components/business/RewardIcon.vue'
import { toast } from '@/composables/useToast'
import {
  listFragmentTypes,
  createFragmentType,
  updateFragmentType,
  deleteFragmentType,
  listFragmentRules,
  createFragmentRule,
  updateFragmentRule,
  deleteFragmentRule,
  type FragmentType,
  type FragmentRule,
  awardFragment,
} from '@/api/fragment'
import {
  listRedemptionRules,
  createRedemptionRule,
  updateRedemptionRule,
  deleteRedemptionRule,
  type RedemptionRule,
  type Tier,
} from '@/api/credit'
import { getFamilySettings, updateFamilySettings } from '@/api/point'
import { listTemplates, type TodoTemplate } from '@/api/todo'
import { listUsers, type User } from '@/api/auth'
import { uploadRewardImage } from '@/api/reward'
import { awardCredit } from '@/api/credit'

const fragmentTypes = ref<FragmentType[]>([])
const fragmentRules = ref<FragmentRule[]>([])
const templates = ref<TodoTemplate[]>([])
const defaultPoints = ref(1)
const redemptionRules = ref<RedemptionRule[]>([])

// 类型弹窗
const showTypeModal = ref(false)
const editingType = ref<FragmentType | null>(null)
const typeForm = ref({ Name: '', Icon: '💎', Color: '#7c3aed', IconURL: '' })

// 规则弹窗
const showRuleModal = ref(false)
const editingRule = ref<FragmentRule | null>(null)
const ruleForm = ref({ TodoTemplateID: 0, FragmentTypeID: 0, AmountPerCompletion: 1 })

const stats = computed(() => ({
  fragmentTypes: fragmentTypes.value.length,
  fragmentRules: fragmentRules.value.length,
  redemptionRules: redemptionRules.value.length,
}))

async function loadAll() {
  try {
    const [types, rules, tpls, settings, redemptions] = await Promise.all([
      listFragmentTypes(),
      listFragmentRules(),
      listTemplates(),
      getFamilySettings(),
      listRedemptionRules(),
    ])
    fragmentTypes.value = types
    fragmentRules.value = rules
    templates.value = tpls
    defaultPoints.value = settings.DefaultPointsPerTodo
    redemptionRules.value = redemptions
  } catch (e: any) {
    toast.error('加载失败：' + (e.message || '未知错误'))
  }
}

async function saveDefaultPoints() {
  try {
    await updateFamilySettings({ DefaultPointsPerTodo: defaultPoints.value })
    toast.success('已保存')
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  }
}

function getTemplateTitle(id: number): string {
  const t = templates.value.find((t) => t.ID === id)
  return t ? t.Title : '未知模板'
}

function getTypeById(id: number): FragmentType | null {
  return fragmentTypes.value.find((t) => t.ID === id) || null
}

function getTypeName(id: number): string {
  const t = fragmentTypes.value.find((t) => t.ID === id)
  return t ? t.Name : '未知碎片'
}

// 类型操作
function openTypeModal(t?: FragmentType) {
  editingType.value = t || null
  typeForm.value = t
    ? { Name: t.Name, Icon: t.Icon || '💎', Color: t.Color || '#7c3aed', IconURL: t.IconURL || '' }
    : { Name: '', Icon: '💎', Color: '#7c3aed', IconURL: '' }
  showTypeModal.value = true
}

async function saveType() {
  if (!typeForm.value.Name.trim()) {
    toast.warning('请输入名称')
    return
  }
  try {
    if (editingType.value) {
      await updateFragmentType(editingType.value.ID, typeForm.value)
    } else {
      await createFragmentType(typeForm.value)
    }
    showTypeModal.value = false
    await loadAll()
    toast.success('已保存')
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  }
}

async function deleteType(t: FragmentType) {
  if (!confirm(`确定删除碎片类型「${t.Name}」吗？相关的碎片流水将保留。`)) return
  try {
    await deleteFragmentType(t.ID)
    await loadAll()
    toast.success('已删除')
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

// 规则操作
function openRuleModal(r?: FragmentRule) {
  editingRule.value = r || null
  ruleForm.value = r
    ? {
        TodoTemplateID: r.TodoTemplateID,
        FragmentTypeID: r.FragmentTypeID,
        AmountPerCompletion: r.AmountPerCompletion,
      }
    : { TodoTemplateID: 0, FragmentTypeID: 0, AmountPerCompletion: 1 }
  showRuleModal.value = true
}

async function saveRule() {
  if (!ruleForm.value.TodoTemplateID || !ruleForm.value.FragmentTypeID) {
    toast.warning('请选择模板和碎片类型')
    return
  }
  try {
    if (editingRule.value) {
      await updateFragmentRule(editingRule.value.ID, ruleForm.value)
    } else {
      await createFragmentRule(ruleForm.value)
    }
    showRuleModal.value = false
    await loadAll()
    toast.success('已保存')
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  }
}

async function deleteRule(r: FragmentRule) {
  if (!confirm('确定删除该碎片规则吗？')) return
  try {
    await deleteFragmentRule(r.ID)
    await loadAll()
    toast.success('已删除')
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

// == 兑换规则相关 = =
const showRedemptionModal = ref(false)
const editingRedemption = ref<RedemptionRule | null>(null)
const redemptionForm = ref({
  FragmentTypeID: 0,
  RewardName: '',
  RewardImage: '',
  Tiers: [
    { cost: 3, amount: 1 },
    { cost: 5, amount: 2 },
  ] as Tier[],
  Active: true,
})

function formatTiers(tiersJSON: string): string {
  try {
    const tiers = JSON.parse(tiersJSON) as Tier[]
    return tiers.map((t) => `${t.cost} 个 → ${t.amount} 张`).join('、')
  } catch {
    return ''
  }
}

function openRedemptionModal(r?: RedemptionRule) {
  editingRedemption.value = r || null
  if (r) {
    let tiers: Tier[] = []
    try {
      tiers = JSON.parse(r.Tiers)
    } catch {
      // ignore
    }
    redemptionForm.value = {
      FragmentTypeID: r.FragmentTypeID,
      RewardName: r.RewardName,
      RewardImage: r.RewardImage || '',
      Tiers: tiers,
      Active: r.Active,
    }
  } else {
    redemptionForm.value = {
      FragmentTypeID: 0,
      RewardName: '',
      RewardImage: '',
      Tiers: [
        { cost: 3, amount: 1 },
        { cost: 5, amount: 2 },
      ],
      Active: true,
    }
  }
  showRedemptionModal.value = true
}

async function saveRedemption() {
  if (!redemptionForm.value.FragmentTypeID || !redemptionForm.value.RewardName.trim()) {
    toast.warning('请填写完整')
    return
  }
  if (redemptionForm.value.Tiers.length === 0) {
    toast.warning('至少一个档位')
    return
  }
  try {
    if (editingRedemption.value) {
      await updateRedemptionRule(editingRedemption.value.ID, redemptionForm.value)
    } else {
      await createRedemptionRule(redemptionForm.value)
    }
    showRedemptionModal.value = false
    await loadAll()
    toast.success('已保存')
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  }
}

async function deleteRedemption(r: RedemptionRule) {
  if (!confirm(`确定删除兑换规则「${r.RewardName}」吗？`)) return
  try {
    await deleteRedemptionRule(r.ID)
    await loadAll()
    toast.success('已删除')
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

const childUsers = ref<User[]>([])
const showAwardModal = ref(false)
const awardForm = ref({
  ChildUserID: 0,
  FragmentTypeID: 0,
  Amount: 1,
  Note: '',
})

async function loadChildUsers() {
  try {
    childUsers.value = await listUsers('child')
  } catch (e) {
    console.error(e)
  }
}

function openAwardModal() {
  awardForm.value = {
    ChildUserID: 0,
    FragmentTypeID: 0,
    Amount: 1,
    Note: '',
  }
  // 默认选第一个碎片类型
  if (fragmentTypes.value.length > 0) {
    awardForm.value.FragmentTypeID = fragmentTypes.value[0].ID
  }
  showAwardModal.value = true
}

async function handleAward() {
  if (!awardForm.value.ChildUserID) {
    toast.warning('请选择孩子')
    return
  }
  if (!awardForm.value.FragmentTypeID) {
    toast.warning('请选择碎片类型')
    return
  }
  if (awardForm.value.Amount <= 0) {
    toast.warning('数量必须大于 0')
    return
  }
  try {
    await awardFragment(awardForm.value)
    const childName =
      childUsers.value.find((u) => u.ID === awardForm.value.ChildUserID)?.DisplayName || ''
    const typeName =
      fragmentTypes.value.find((t) => t.ID === awardForm.value.FragmentTypeID)?.Name || ''
    toast.success(`已给 ${childName} 发放 ${awardForm.value.Amount} 个${typeName}`)
    showAwardModal.value = false
  } catch (e: any) {
    toast.error('发放失败：' + (e.message || '未知错误'))
  }
}

// ====== 图片上传相关 ======

const typeImageInputRef = ref<HTMLInputElement>()
const uploadingTypeImage = ref(false)

function triggerTypeImageUpload() {
  typeImageInputRef.value?.click()
}

async function handleTypeImageChange(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  uploadingTypeImage.value = true
  try {
    const res = await uploadRewardImage(file)
    typeForm.value.IconURL = res.URL
    toast.success('图片已上传')
  } catch (e: any) {
    toast.error('上传失败：' + (e.message || '未知错误'))
  } finally {
    uploadingTypeImage.value = false
    target.value = ''
  }
}

const ruleImageInputRef = ref<HTMLInputElement>()
const uploadingRuleImage = ref(false)

function triggerRuleImageUpload() {
  ruleImageInputRef.value?.click()
}

async function handleRuleImageChange(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  uploadingRuleImage.value = true
  try {
    const res = await uploadRewardImage(file)
    redemptionForm.value.RewardImage = res.URL
    toast.success('图片已上传')
  } catch (e: any) {
    toast.error('上传失败：' + (e.message || '未知错误'))
  } finally {
    uploadingRuleImage.value = false
    target.value = ''
  }
}

const showAwardCreditModal = ref(false)
const awardCreditForm = ref({
  ChildUserID: 0,
  RuleID: 0,
  RewardName: '',
  RewardImage: '',
  Count: 1,
  Note: '',
})

const awardCreditImageInputRef = ref<HTMLInputElement>()
const uploadingAwardCreditImage = ref(false)

function getRuleById(id: number) {
  return redemptionRules.value.find((r) => r.ID === id) || null
}

function openAwardCreditModal() {
  awardCreditForm.value = {
    ChildUserID: 0,
    RuleID: 0,
    RewardName: '',
    RewardImage: '',
    Count: 1,
    Note: '',
  }
  // 如果只有一个活跃规则，自动选中
  const activeRules = redemptionRules.value.filter((r) => r.Active)
  if (activeRules.length === 1) {
    awardCreditForm.value.RuleID = activeRules[0].ID
  }
  showAwardCreditModal.value = true
}

function triggerAwardCreditImageUpload() {
  awardCreditImageInputRef.value?.click()
}

async function handleAwardCreditImageChange(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  uploadingAwardCreditImage.value = true
  try {
    const res = await uploadRewardImage(file)
    awardCreditForm.value.RewardImage = res.URL
    toast.success('图片已上传')
  } catch (e: any) {
    toast.error('上传失败：' + (e.message || '未知错误'))
  } finally {
    uploadingAwardCreditImage.value = false
    target.value = ''
  }
}

async function handleAwardCredit() {
  if (!awardCreditForm.value.ChildUserID) {
    toast.warning('请选择孩子')
    return
  }
  if (awardCreditForm.value.RuleID === 0 && !awardCreditForm.value.RewardName.trim()) {
    toast.warning('请填写券名')
    return
  }
  if (awardCreditForm.value.Count <= 0) {
    toast.warning('数量必须大于 0')
    return
  }

  try {
    const payload: any = {
      ChildUserID: awardCreditForm.value.ChildUserID,
      Count: awardCreditForm.value.Count,
      Note: awardCreditForm.value.Note,
    }
    if (awardCreditForm.value.RuleID > 0) {
      payload.RuleID = awardCreditForm.value.RuleID
    } else {
      payload.RewardName = awardCreditForm.value.RewardName.trim()
      payload.RewardImage = awardCreditForm.value.RewardImage
    }

    const res = await awardCredit(payload)
    const childName =
      childUsers.value.find((u) => u.ID === awardCreditForm.value.ChildUserID)?.DisplayName || ''
    toast.success(`已给 ${childName} 发放 ${res.Count} 张券`)
    showAwardCreditModal.value = false
  } catch (e: any) {
    toast.error('发放失败：' + (e.message || '未知错误'))
  }
}

onMounted(async () => {
  await Promise.all([loadAll(), loadChildUsers()])
})
</script>
