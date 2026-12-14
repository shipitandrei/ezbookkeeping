import { type TypeAndName } from './base.ts';

export class SavingsGoalStatus implements TypeAndName {
    private static readonly allInstances: SavingsGoalStatus[] = [];

    public static readonly Active = new SavingsGoalStatus(1, 'Active');
    public static readonly Archived = new SavingsGoalStatus(2, 'Archived');

    public readonly type: number;
    public readonly name: string;

    private constructor(type: number, name: string) {
        this.type = type;
        this.name = name;

        SavingsGoalStatus.allInstances.push(this);
    }

    public static values(): SavingsGoalStatus[] {
        return SavingsGoalStatus.allInstances;
    }

    public static valueOf(type: number): SavingsGoalStatus | null {
        for (const status of SavingsGoalStatus.allInstances) {
            if (status.type === type) {
                return status;
            }
        }

        return null;
    }
}
