import { SavingsGoalStatus } from '@/core/savings_goal.ts';

export class SavingsGoal implements SavingsGoalInfoResponse {
    public id: string;
    public name: string;
    public description: string;
    public targetAmount: string;
    public initialAmount: string;
    public savedAmount: string;
    public currency: string;
    public targetDate?: number;
    public accountId: string;
    public status: number;
    public displayOrder: number;
    public linkedTransactionCount: number;
    public createdTime: number;

    private constructor(id: string, name: string, description: string, targetAmount: string, initialAmount: string, savedAmount: string, currency: string, targetDate: number | undefined, accountId: string, status: number, displayOrder: number, linkedTransactionCount: number, createdTime: number) {
        this.id = id;
        this.name = name;
        this.description = description;
        this.targetAmount = targetAmount;
        this.initialAmount = initialAmount;
        this.savedAmount = savedAmount;
        this.currency = currency;
        this.targetDate = targetDate;
        this.accountId = accountId;
        this.status = status;
        this.displayOrder = displayOrder;
        this.linkedTransactionCount = linkedTransactionCount;
        this.createdTime = createdTime;
    }

    public get numericTargetAmount(): number {
        return parseInt(this.targetAmount || '0', 10) || 0;
    }

    public set numericTargetAmount(value: number) {
        this.targetAmount = value.toString(10);
    }

    public get numericInitialAmount(): number {
        return parseInt(this.initialAmount || '0', 10) || 0;
    }

    public set numericInitialAmount(value: number) {
        this.initialAmount = value.toString(10);
    }

    public get numericSavedAmount(): number {
        return parseInt(this.savedAmount || '0', 10) || 0;
    }

    public get archived(): boolean {
        return this.status === SavingsGoalStatus.Archived.type;
    }

    public set archived(value: boolean) {
        this.status = value ? SavingsGoalStatus.Archived.type : SavingsGoalStatus.Active.type;
    }

    public get completionPercent(): number {
        const targetAmount = this.numericTargetAmount;

        if (targetAmount <= 0) {
            return 0;
        }

        const savedAmount = this.numericSavedAmount;

        if (savedAmount <= 0) {
            return 0;
        }

        const percent = Math.floor((savedAmount * 100) / targetAmount);

        return Math.min(percent, 100);
    }

    public toCreateRequest(clientSessionId: string): SavingsGoalCreateRequest {
        return {
            name: this.name,
            description: this.description,
            targetAmount: this.targetAmount,
            initialAmount: this.numericInitialAmount !== 0 ? this.initialAmount : undefined,
            currency: this.currency,
            targetDate: this.targetDate,
            accountId: this.accountId,
            clientSessionId: clientSessionId
        };
    }

    public toModifyRequest(): SavingsGoalModifyRequest {
        return {
            id: this.id,
            name: this.name,
            description: this.description,
            targetAmount: this.targetAmount,
            initialAmount: this.numericInitialAmount !== 0 ? this.initialAmount : undefined,
            currency: this.currency,
            targetDate: this.targetDate,
            accountId: this.accountId
        };
    }

    public clone(): SavingsGoal {
        return new SavingsGoal(this.id, this.name, this.description, this.targetAmount, this.initialAmount, this.savedAmount, this.currency, this.targetDate, this.accountId, this.status, this.displayOrder, this.linkedTransactionCount, this.createdTime);
    }

    public static of(goalResponse: SavingsGoalInfoResponse): SavingsGoal {
        return new SavingsGoal(goalResponse.id, goalResponse.name, goalResponse.description, goalResponse.targetAmount, goalResponse.initialAmount, goalResponse.savedAmount, goalResponse.currency, goalResponse.targetDate, goalResponse.accountId, goalResponse.status, goalResponse.displayOrder, goalResponse.linkedTransactionCount, goalResponse.createdTime);
    }

    public static ofMulti(goalResponses: SavingsGoalInfoResponse[]): SavingsGoal[] {
        const goals: SavingsGoal[] = [];

        for (const goalResponse of goalResponses) {
            goals.push(SavingsGoal.of(goalResponse));
        }

        return goals;
    }

    public static createNewGoal(name?: string, currency?: string, accountId?: string): SavingsGoal {
        return new SavingsGoal('', name || '', '', '0', '0', '0', currency || '', undefined, accountId || '', SavingsGoalStatus.Active.type, 0, 0, 0);
    }
}

export interface SavingsGoalCreateRequest {
    readonly name: string;
    readonly description: string;
    readonly targetAmount: string;
    readonly initialAmount?: string;
    readonly currency: string;
    readonly targetDate?: number;
    readonly accountId: string;
    readonly clientSessionId: string;
}

export interface SavingsGoalModifyRequest {
    readonly id: string;
    readonly name: string;
    readonly description: string;
    readonly targetAmount: string;
    readonly initialAmount?: string;
    readonly currency: string;
    readonly targetDate?: number;
    readonly accountId: string;
}

export interface SavingsGoalArchiveRequest {
    readonly id: string;
    readonly archived: boolean;
}

export interface SavingsGoalMoveRequest {
    readonly newDisplayOrders: SavingsGoalNewDisplayOrderRequest[];
}

export interface SavingsGoalNewDisplayOrderRequest {
    readonly id: string;
    readonly displayOrder: number;
}

export interface SavingsGoalDeleteRequest {
    readonly id: string;
}

export interface SavingsGoalTransactionUnlinkRequest {
    readonly transactionId: string;
}

export interface SavingsGoalInfoResponse {
    readonly id: string;
    readonly name: string;
    readonly description: string;
    readonly targetAmount: string;
    readonly initialAmount: string;
    readonly savedAmount: string;
    readonly currency: string;
    readonly targetDate?: number;
    readonly accountId: string;
    readonly status: number;
    readonly displayOrder: number;
    readonly linkedTransactionCount: number;
    readonly createdTime: number;
}
