import { describe, expect, it } from 'vitest';

import { SavingsGoalStatus } from '@/core/savings_goal.ts';

import { SavingsGoal } from '@/models/savings_goal.ts';

function createGoal(id: string, targetAmount: string, savedAmount: string, displayOrder: number = 1, status: number = SavingsGoalStatus.Active.type): SavingsGoal {
    return SavingsGoal.of({
        id: id,
        name: id,
        description: '',
        targetAmount: targetAmount,
        initialAmount: '0',
        savedAmount: savedAmount,
        currency: 'USD',
        accountId: '1001',
        status: status,
        displayOrder: displayOrder,
        linkedTransactionCount: 0,
        createdTime: 0
    });
}

describe('SavingsGoal.completionPercent', () => {
    it('should return zero when target amount is zero', () => {
        const goal = createGoal('1', '0', '1000');

        expect(goal.completionPercent).toBe(0);
    });

    it('should return zero when saved amount is negative', () => {
        const goal = createGoal('1', '1000', '-500');

        expect(goal.completionPercent).toBe(0);
    });

    it('should return floor of saved/target percentage', () => {
        const goal = createGoal('1', '1000', '555');

        expect(goal.completionPercent).toBe(55);
    });

    it('should cap at 100 percent when saved amount exceeds target amount', () => {
        const goal = createGoal('1', '1000', '2000');

        expect(goal.completionPercent).toBe(100);
    });
});

describe('SavingsGoal.toCreateRequest', () => {
    it('should omit initial amount when it is zero', () => {
        const goal = SavingsGoal.createNewGoal('New Car', 'USD', '1001');

        const request = goal.toCreateRequest('session-1');

        expect(request.name).toBe('New Car');
        expect(request.currency).toBe('USD');
        expect(request.accountId).toBe('1001');
        expect(request.clientSessionId).toBe('session-1');
        expect(request.initialAmount).toBeUndefined();
    });

    it('should include initial amount when it is not zero', () => {
        const goal = SavingsGoal.createNewGoal('New Car', 'USD', '1001');
        goal.numericInitialAmount = 5000;

        const request = goal.toCreateRequest('session-1');

        expect(request.initialAmount).toBe('5000');
    });
});

describe('SavingsGoal.archived', () => {
    it('should reflect status changes', () => {
        const goal = createGoal('1', '1000', '0', 1);

        expect(goal.archived).toBe(false);

        goal.archived = true;

        expect(goal.status).toBe(SavingsGoalStatus.Archived.type);
        expect(goal.archived).toBe(true);
    });
});

describe('SavingsGoal.ofMulti', () => {
    it('should create multiple goals from responses', () => {
        const goals = SavingsGoal.ofMulti([
            {
                id: '1',
                name: 'Emergency Fund',
                description: '',
                targetAmount: '100000',
                initialAmount: '0',
                savedAmount: '50000',
                currency: 'USD',
                accountId: '1001',
                status: SavingsGoalStatus.Active.type,
                displayOrder: 1,
                linkedTransactionCount: 3,
                createdTime: 0
            },
            {
                id: '2',
                name: 'Vacation',
                description: '',
                targetAmount: '50000',
                initialAmount: '0',
                savedAmount: '0',
                currency: 'EUR',
                accountId: '1002',
                status: SavingsGoalStatus.Archived.type,
                displayOrder: 2,
                linkedTransactionCount: 0,
                createdTime: 0
            }
        ]);

        expect(goals.length).toBe(2);
        expect(goals[0]!.name).toBe('Emergency Fund');
        expect(goals[0]!.numericSavedAmount).toBe(50000);
        expect(goals[0]!.archived).toBe(false);
        expect(goals[1]!.archived).toBe(true);
    });
});
