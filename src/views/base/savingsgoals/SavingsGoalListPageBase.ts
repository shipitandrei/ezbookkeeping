import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useUserStore } from '@/stores/user.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useSavingsGoalsStore } from '@/stores/savingsGoal.ts';

import { isDefined } from '@/lib/common.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';

import type { SavingsGoal } from '@/models/savings_goal.ts';

export function useSavingsGoalListPageBase() {
    const { formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

    const userStore = useUserStore();
    const accountsStore = useAccountsStore();
    const savingsGoalsStore = useSavingsGoalsStore();

    const loading = ref<boolean>(true);
    const showArchived = ref<boolean>(false);
    const displayOrderModified = ref<boolean>(false);

    const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);

    const allSavingsGoals = computed<SavingsGoal[]>(() => savingsGoalsStore.allSavingsGoals);
    const allSavingsGoalsCount = computed<number>(() => savingsGoalsStore.allAvailableSavingsGoalsCount);

    const hasGoals = computed<boolean>(() => {
        if (showArchived.value) {
            return savingsGoalsStore.allAvailableSavingsGoalsCount > 0;
        } else {
            return savingsGoalsStore.allActiveSavingsGoals.length > 0;
        }
    });

    const totalSavedAmount = computed<string>(() => {
        let total = 0;

        for (const goal of savingsGoalsStore.allActiveSavingsGoals) {
            total += goal.numericSavedAmount;
        }

        return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(total), defaultCurrency.value);
    });

    function isDefinedAccount(accountId: string): boolean {
        return isDefined(accountsStore.allAccountsMap[accountId]);
    }

    function goalAccountName(goal: SavingsGoal): string {
        const account = accountsStore.allAccountsMap[goal.accountId];

        if (account) {
            return account.name;
        }

        return '';
    }

    function goalSavedAmount(goal: SavingsGoal): string {
        return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(goal.numericSavedAmount), goal.currency);
    }

    function goalTargetAmount(goal: SavingsGoal): string {
        return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(goal.numericTargetAmount), goal.currency);
    }

    function goalRemainingAmount(goal: SavingsGoal): string {
        return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(goal.numericTargetAmount - goal.numericSavedAmount), goal.currency);
    }

    return {
        // states
        loading,
        showArchived,
        displayOrderModified,
        // computed states
        defaultCurrency,
        allSavingsGoals,
        allSavingsGoalsCount,
        hasGoals,
        totalSavedAmount,
        // functions
        isDefinedAccount,
        goalAccountName,
        goalSavedAmount,
        goalTargetAmount,
        goalRemainingAmount
    };
}
