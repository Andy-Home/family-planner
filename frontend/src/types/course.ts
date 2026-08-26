export interface Course {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  DeletedAt: string | null
  ChildName: string
  CourseName: string
  TotalHours: number
  RemainingHours: number
  PricePerHour: number
  TotalPrice: number
  Teacher: string
  Location: string
  Transactions?: CourseTransaction[]
}

export interface CourseTransaction {
  ID: number
  CourseID: number
  ChangeAmount: number      // 正数为增加，负数为消耗
  TransactionType: string   // 'add', 'gift', 'consume'
  TransactionDate: string
  Note: string
  PaidAmount: number        // 实付金额（仅增加时有意义）
  CreatedAt: string
}