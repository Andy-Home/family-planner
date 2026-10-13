export interface Course {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  DeletedAt: string | null
  ChildUserID: number
  ChildName: string
  CourseName: string
  TotalHours: number
  RemainingHours: number
  PricePerHour: number
  TotalPrice: number
  Teacher: string
  Location: string
}

export interface CourseTransaction {
  ID: number
  CourseID: number
  ChangeAmount: number        // 正为增加，负为消耗
  TransactionType: string     // 'add', 'gift', 'consume'
  TransactionDate: string
  Note: string
  PaidAmount: number
  CreatedAt: string
}