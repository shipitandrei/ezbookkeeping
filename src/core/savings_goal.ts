export class SavingsGoalStatus {
    private static readonly allSavingsGoalStatuses = [
        SavingsGoalStatus.Active,
        SavingsGoalStatus.Archived
    ];

    private constructor(readonly type: number, readonly name: string) {
    }

    public static readonly Active = new SavingsGoalStatus(1, 'Active');
    public static readonly Archived = new SavingsGoalStatus(2, 'Archived');

    public static values(): SavingsGoalStatus[] {
        return SavingsGoalStatus.allSavingsGoalStatuses;
    }

    public static valueOf(type: number): SavingsGoalStatus | null {
        for (const status of SavingsGoalStatus.allSavingsGoalStatuses) {
            if (status.type === type) {
                return status;
            }
        }

        return null;
    }
}
