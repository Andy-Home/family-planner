import { ref } from 'vue'
import { usePetStore } from '../stores/petStore'

export function usePetInteraction() {
  const petStore = usePetStore()

  const isBouncing = ref(false)
  const showBubble = ref(false)
  const bubbleText = ref('')

  const interact = () => {
    if (petStore.isSleeping) return

    isBouncing.value = true
    setTimeout(() => {
      isBouncing.value = false
    }, 500)

    petStore.addLocalExp(5)

    const messages = ['好舒服~', '今天也要加油！', '嘿嘿，又升级啦？', '记得做待办哦~']
    bubbleText.value = messages[Math.floor(Math.random() * messages.length)]
    showBubble.value = true

    setTimeout(() => {
      showBubble.value = false
    }, 2500)
  }

  return { isBouncing, showBubble, bubbleText, interact }
}
