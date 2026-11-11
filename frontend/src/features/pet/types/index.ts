// frontend/src/features/pet/types/index.ts
export type PetMood = 'happy' | 'neutral' | 'sad'

export interface PetState {
  name: string
  level: number
  exp: number
  maxExp: number
  mood: PetMood
  lastInteractAt: string
}
