<template>
    <v-row class="match-height">
        <v-col cols="12">
            <v-card :loading="loading || updating">
                <template #title>
                    <div class="title-and-toolbar d-flex align-center">
                        <v-btn class="me-2" color="default" variant="text" density="comfortable"
                               :aria-label="tt('Back')" :icon="true" @click="back">
                            <v-icon :icon="mdiArrowLeft" size="24"/>
                            <v-tooltip activator="parent">{{ tt('Back') }}</v-tooltip>
                        </v-btn>
                        <span>{{ currentGoal ? currentGoal.name : tt('Savings Goal') }}</span>
                        <v-chip class="ms-2" size="x-small" color="secondary" v-if="currentGoal && currentGoal.archived">{{ tt('Archived') }}</v-chip>
                        <v-spacer/>
                        <v-btn class="ms-2" color="primary" variant="tonal"
                               :disabled="loading || updating || !currentGoal || currentGoal.archived"
                               @click="showContributionDialog(true)">{{ tt('pageSpecific.savingsGoalDetailPage.addContribution') }}</v-btn>
                        <v-btn class="ms-2" color="default" variant="outlined"
                               :disabled="loading || updating || !currentGoal || currentGoal.archived"
                               @click="showContributionDialog(false)">{{ tt('pageSpecific.savingsGoalDetailPage.addWithdrawal') }}</v-btn>
                        <v-btn class="ms-2" color="primary" variant="outlined"
                               :disabled="loading || updating"
                               v-if="canUseAccountBalanceAsSavedAmount"
                               @click="useAccountBalanceAsSavedAmount">{{ tt('pageSpecific.savingsGoalDetailPage.useAccountBalanceAsSavedAmount') }}</v-btn>
                        <v-btn density="comfortable" color="default" variant="text" class="ms-2"
                               :aria-label="tt('More')" :disabled="loading || updating" :icon="true">
                            <v-icon :icon="mdiDotsVertical" />
                            <v-menu activator="parent">
                                <v-list>
                                    <v-list-item :prepend-icon="mdiPencilOutline"
                                                 :title="tt('Edit')"
                                                 @click="editGoal"></v-list-item>
                                    <v-list-item :prepend-icon="currentGoal && currentGoal.archived ? mdiArchiveArrowUpOutline : mdiArchiveOutline"
                                                 :title="currentGoal && currentGoal.archived ? tt('Unarchive') : tt('Archive')"
                                                 v-if="currentGoal"
                                                 @click="archiveGoal(!currentGoal.archived)"></v-list-item>
                                    <v-divider class="my-2"/>
                                    <v-list-item :prepend-icon="mdiDeleteOutline"
                                                 :title="tt('Delete')"
                                                 @click="removeGoal"></v-list-item>
                                </v-list>
                            </v-menu>
                        </v-btn>
                    </div>
                </template>

                <v-card-text v-if="currentGoal">
                    <v-row class="savings-goal-summary">
                        <v-col cols="12" md="4">
                            <div class="text-medium-emphasis">{{ tt('pageSpecific.savingsGoalListPage.savedAmount') }}</div>
                            <div class="text-body-large text-primary">{{ goalSavedAmountDisplay }}</div>
                        </v-col>
                        <v-col cols="12" md="4" v-if="currentGoal.numericTargetAmount > 0">
                            <div class="text-medium-emphasis">{{ tt('pageSpecific.savingsGoalListPage.targetAmount') }}</div>
                            <div class="text-body-large">{{ goalTargetAmountDisplay }}</div>
                        </v-col>
                        <v-col cols="12" md="4" v-if="currentGoal.numericTargetAmount > 0">
                            <div class="text-medium-emphasis">{{ tt('pageSpecific.savingsGoalDetailPage.remainingAmount') }}</div>
                            <div class="text-body-large">{{ goalRemainingAmountDisplay }}</div>
                        </v-col>
                    </v-row>

                    <v-progress-linear class="savings-goal-detail-progressbar" rounded
                                       :model-value="currentGoal.completionPercent" color="primary"/>
                    <div class="text-end text-medium-emphasis mt-1">{{ currentGoal.completionPercent }}%</div>

                    <div class="text-medium-emphasis mt-2" v-if="currentGoal.description">{{ currentGoal.description }}</div>

                    <v-row class="mt-2">
                        <v-col cols="12" md="4">
                            <span class="text-medium-emphasis">{{ tt('pageSpecific.savingsGoalEditPage.linkedAccount') }}</span>
                            <span class="ms-2">{{ linkedAccountName }}</span>
                        </v-col>
                        <v-col cols="12" md="4">
                            <span class="text-medium-emphasis">{{ tt('pageSpecific.savingsGoalDetailPage.accountBalance') }}</span>
                            <span class="ms-2">{{ linkedAccountBalanceDisplay }}</span>
                        </v-col>
                        <v-col cols="12" md="4" v-if="currentGoal.targetDate">
                            <span class="text-medium-emphasis">{{ tt('pageSpecific.savingsGoalEditPage.targetDate') }}</span>
                            <span class="ms-2">{{ targetDateDisplay }}</span>
                        </v-col>
                    </v-row>
                </v-card-text>
            </v-card>
        </v-col>

        <v-col cols="12">
            <v-card>
                <template #title>
                    <span>{{ tt('pageSpecific.savingsGoalDetailPage.contributions') }}</span>
                </template>

                <v-table class="table-striped" :hover="!loadingTransactions" v-if="transactions && transactions.length > 0">
                    <thead>
                    <tr>
                        <th>{{ tt('pageSpecific.savingsGoalDetailPage.transactionType') }}</th>
                        <th>{{ tt('Transaction Time') }}</th>
                        <th>{{ tt('Comment') }}</th>
                        <th class="text-end">{{ tt('Amount') }}</th>
                        <th class="text-end">{{ tt('Operation') }}</th>
                    </tr>
                    </thead>

                    <tbody>
                    <tr :key="transaction.id" v-for="transaction in transactions">
                        <td>{{ getTransactionTitle(transaction) }}</td>
                        <td>{{ getTransactionDateDisplay(transaction) }}</td>
                        <td>{{ transaction.comment }}</td>
                        <td class="text-end" :class="isTransactionContribution(transaction) ? 'text-income' : 'text-expense'">
                            {{ getTransactionAmountDisplay(transaction) }}
                        </td>
                        <td class="text-end">
                            <v-btn class="px-2" color="default"
                                   density="comfortable" variant="text"
                                   :prepend-icon="mdiLinkOff"
                                   @click="unlink(transaction)">
                                {{ tt('pageSpecific.savingsGoalDetailPage.unlink') }}
                            </v-btn>
                        </td>
                    </tr>
                    </tbody>

                    <tbody v-if="hasMoreTransactions">
                    <tr>
                        <td colspan="5" class="text-center">
                            <v-btn color="default" variant="text" :loading="loadingMoreTransactions"
                                   @click="loadMoreTransactions">{{ tt('pageSpecific.savingsGoalDetailPage.loadMore') }}</v-btn>
                        </td>
                    </tr>
                    </tbody>
                </v-table>

                <v-table class="table-striped" v-else-if="!loadingTransactions">
                    <tbody>
                    <tr>
                        <td>{{ tt('pageSpecific.savingsGoalDetailPage.noContributions') }}</td>
                    </tr>
                    </tbody>
                </v-table>
            </v-card>
        </v-col>
    </v-row>

    <savings-goal-edit-dialog ref="editDialog"/>
    <savings-goal-contribution-dialog ref="contributionDialog"/>
    <confirm-dialog ref="confirmDialog"/>
</template>

<script setup lang="ts">
import SavingsGoalEditDialog from './dialogs/EditDialog.vue';
import SavingsGoalContributionDialog from './dialogs/ContributionDialog.vue';
import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';

import { ref, computed, useTemplateRef } from 'vue';
import { useRoute, useRouter } from 'vue-router';

import { useI18n } from '@/locales/helpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useSavingsGoalsStore } from '@/stores/savingsGoal.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import type { TransactionInfoResponse } from '@/models/transaction.ts';
import type { SavingsGoal } from '@/models/savings_goal.ts';

import { parseDateTimeFromUnixTimeWithTimezoneOffset, getTimezoneOffsetMinutes } from '@/lib/datetime.ts';
import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';

import {
    mdiArrowLeft,
    mdiPencilOutline,
    mdiDeleteOutline,
    mdiArchiveOutline,
    mdiArchiveArrowUpOutline,
    mdiLinkOff,
    mdiDotsVertical
} from '@mdi/js';

type EditDialogType = InstanceType<typeof SavingsGoalEditDialog>;
type ContributionDialogType = InstanceType<typeof SavingsGoalContributionDialog>;
type ConfirmDialogType = InstanceType<typeof ConfirmDialog>;

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToLongDate } = useI18n();

const route = useRoute();
const router = useRouter();
const accountsStore = useAccountsStore();
const transactionsStore = useTransactionsStore();
const savingsGoalsStore = useSavingsGoalsStore();
const desktopPageStore = useDesktopPageStore();

const editDialog = useTemplateRef<EditDialogType>('editDialog');
const contributionDialog = useTemplateRef<ContributionDialogType>('contributionDialog');
const confirmDialog = useTemplateRef<ConfirmDialogType>('confirmDialog');

const loading = ref<boolean>(true);
const updating = ref<boolean>(false);
const loadingTransactions = ref<boolean>(false);
const loadingMoreTransactions = ref<boolean>(false);

const goalId = ref<string>('');
const transactions = ref<TransactionInfoResponse[]>([]);
const transactionTotalCount = ref<number>(0);
const transactionPage = ref<number>(0);
const hasMoreTransactions = ref<boolean>(false);

const TRANSACTION_PAGE_COUNT = 20;

const currentGoal = computed<SavingsGoal | null>(() => savingsGoalsStore.allSavingsGoalsMap[goalId.value] || null);
const linkedAccountName = computed<string>(() => {
    if (!currentGoal.value) {
        return '';
    }

    const account = accountsStore.allAccountsMap[currentGoal.value.accountId];
    return account ? account.name : '';
});
const linkedAccountBalance = computed<number>(() => {
    if (!currentGoal.value) {
        return 0;
    }

    const account = accountsStore.allAccountsMap[currentGoal.value.accountId];
    return account ? (account.numericBalance || 0) : 0;
});
const linkedAccountBalanceDisplay = computed<string>(() => currentGoal.value ? formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(linkedAccountBalance.value), currentGoal.value.currency) : '');
const accountBalanceInitialAmount = computed<number>(() => {
    if (!currentGoal.value) {
        return 0;
    }

    const linkedAmount = currentGoal.value.numericSavedAmount - currentGoal.value.numericInitialAmount;
    return Math.max(0, linkedAccountBalance.value - linkedAmount);
});
const canUseAccountBalanceAsSavedAmount = computed<boolean>(() => !!currentGoal.value && !currentGoal.value.archived && accountBalanceInitialAmount.value !== currentGoal.value.numericInitialAmount);
const goalSavedAmountDisplay = computed<string>(() => currentGoal.value ? formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(currentGoal.value.numericSavedAmount), currentGoal.value.currency) : '');
const goalTargetAmountDisplay = computed<string>(() => currentGoal.value ? formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(currentGoal.value.numericTargetAmount), currentGoal.value.currency) : '');
const goalRemainingAmountDisplay = computed<string>(() => currentGoal.value ? formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(currentGoal.value.numericTargetAmount - currentGoal.value.numericSavedAmount), currentGoal.value.currency) : '');
const targetDateDisplay = computed<string>(() => {
    if (!currentGoal.value || !currentGoal.value.targetDate) {
        return '';
    }

    const dateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(currentGoal.value.targetDate, getTimezoneOffsetMinutes(currentGoal.value.targetDate));
    return formatDateTimeToLongDate(dateTime);
});

function init(): void {
    goalId.value = (route.query['id'] as string) || '';

    savingsGoalsStore.loadAllSavingsGoals({ force: false }).then(() => {
        loading.value = false;
        loadGoalTransactions(true);
    }).catch(error => {
        loading.value = false;

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });

    accountsStore.loadAllAccounts({ force: false }).catch(() => {
        //
    });
}

function back(): void {
    router.back();
}

function loadGoalTransactions(force: boolean): void {
    if (!currentGoal.value) {
        return;
    }

    if (force) {
        loadingTransactions.value = true;
    } else {
        loadingMoreTransactions.value = true;
    }

    services.getSavingsGoalTransactions({
        savingsGoalId: currentGoal.value.id,
        page: transactionPage.value,
        count: TRANSACTION_PAGE_COUNT
    }).then(response => {
        const data = response.data;

        if (!data || !data.success || !data.result) {
            desktopPageStore.addToast('Unable to retrieve transactions');

            loadingTransactions.value = false;
            loadingMoreTransactions.value = false;
            return;
        }

        if (force || transactionPage.value === 0) {
            transactions.value = data.result.items || [];
        } else {
            transactions.value = transactions.value.concat(data.result.items || []);
        }

        if (data.result.totalCount) {
            transactionTotalCount.value = data.result.totalCount;
        }

        hasMoreTransactions.value = transactions.value.length < transactionTotalCount.value;

        loadingTransactions.value = false;
        loadingMoreTransactions.value = false;
    }).catch(error => {
        loadingTransactions.value = false;
        loadingMoreTransactions.value = false;

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function loadMoreTransactions(): void {
    transactionPage.value++;
    loadGoalTransactions(false);
}

function isTransactionContribution(transaction: TransactionInfoResponse): boolean {
    return transaction.destinationAccountId === (currentGoal.value?.accountId || '');
}

function getTransactionTitle(transaction: TransactionInfoResponse): string {
    if (isTransactionContribution(transaction)) {
        return tt('pageSpecific.savingsGoalDetailPage.fromAccount', { account: accountsStore.allAccountsMap[transaction.sourceAccountId]?.name || '' });
    } else {
        return tt('pageSpecific.savingsGoalDetailPage.toAccount', { account: accountsStore.allAccountsMap[transaction.destinationAccountId]?.name || '' });
    }
}

function getTransactionAmountDisplay(transaction: TransactionInfoResponse): string {
    const amount = isTransactionContribution(transaction) ? transaction.sourceAmount : -transaction.sourceAmount;
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(amount), currentGoal.value?.currency || '');
}

function getTransactionDateDisplay(transaction: TransactionInfoResponse): string {
    const dateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.time, getTimezoneOffsetMinutes(transaction.time));
    return formatDateTimeToLongDate(dateTime);
}

function refreshGoal(): void {
    savingsGoalsStore.loadAllSavingsGoals({ force: true }).catch(() => {
        //
    });
}

function showContributionDialog(contribution: boolean): void {
    if (!currentGoal.value) {
        return;
    }

    if (currentGoal.value.archived) {
        desktopPageStore.addToast(tt('pageSpecific.savingsGoalDetailPage.cannotModifyArchivedGoal'));
        return;
    }

    contributionDialog.value?.open(currentGoal.value, contribution);
}

function editGoal(): void {
    if (!currentGoal.value) {
        return;
    }

    editDialog.value?.open(currentGoal.value);
}

function archiveGoal(archived: boolean): void {
    if (!currentGoal.value) {
        return;
    }

    updating.value = true;

    savingsGoalsStore.archiveSavingsGoal({
        goal: currentGoal.value,
        archived: archived
    }).then(() => {
        updating.value = false;
    }).catch(error => {
        updating.value = false;

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function useAccountBalanceAsSavedAmount(): void {
    if (!currentGoal.value || updating.value) {
        return;
    }

    const updatedGoal = currentGoal.value.clone();
    updatedGoal.numericInitialAmount = accountBalanceInitialAmount.value;

    updating.value = true;

    savingsGoalsStore.saveSavingsGoal({
        goal: updatedGoal
    }).then(() => {
        updating.value = false;
    }).catch(error => {
        updating.value = false;

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function removeGoal(): void {
    if (!currentGoal.value) {
        return;
    }

    confirmDialog.value?.open(tt('pageSpecific.savingsGoalListPage.deleteGoalConfirmTip')).then(() => {
        updating.value = true;

        savingsGoalsStore.deleteSavingsGoal({
            goal: currentGoal.value!
        }).then(() => {
            updating.value = false;
            back();
        }).catch(error => {
            updating.value = false;

            if (!error.processed) {
                desktopPageStore.addErrorToast(error);
            }
        });
    });
}

function unlink(transaction: TransactionInfoResponse): void {
    updating.value = true;

    services.unlinkSavingsGoalTransaction({
        transactionId: transaction.id
    }).then(response => {
        const data = response.data;

        if (!data || !data.success || !data.result) {
            updating.value = false;
            desktopPageStore.addToast(tt('pageSpecific.savingsGoalDetailPage.unableToUnlinkTransaction'));
            return;
        }

        transactionPage.value = 0;
        loadGoalTransactions(true);
        refreshGoal();

        transactionsStore.updateStoreInvalidState({
            reconciliationStatement: true,
            accountList: true,
            overview: true,
            statistics: true,
            explorer: true
        });

        updating.value = false;
    }).catch(error => {
        updating.value = false;

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

init();
</script>

<style>
.savings-goal-detail-progressbar {
    height: 10px;
}
</style>
