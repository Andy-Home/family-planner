export const transactionTypeMap: Record<string, string> = {
    add: '购买',
    gift: '赠送',
    consume: '消耗',
}

export const getTransactionTypeLabel = (type: string): string => {
    return transactionTypeMap[type] || type
}

export const getTransactionTypeColor = (type: string): string => {
    switch (type) {
        case 'add': return 'text-green-600'
        case 'gift': return 'text-blue-600'
        case 'consume': return 'text-red-500'
        default: return 'text-gray-600'
    }
}

export const getTransactionTypeIcon = (type: string): string => {
    switch (type) {
        case 'add': return '💰'
        case 'gift': return '🎁'
        case 'consume': return '📝'
        default: return '📋'
    }
}

export const getTransactionStatusClass = (deletedAt: string | null): string => {
    return deletedAt ? 'opacity-50 line-through' : ''
}

export const isDeleted = (deletedAt: string | null): boolean => {
    return deletedAt !== null && deletedAt !== undefined && deletedAt !== ''
}