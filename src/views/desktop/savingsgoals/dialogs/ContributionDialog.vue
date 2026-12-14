<template>
    <v-dialog width="640" :persistent="submitting" v-model="showState">
        <one-column-dialog-layout :disabled="submitting"
                                  :title="dialogTitle" :cancel-button-title="tt('Cancel')"
                                  @cancel="cancel">
            <template #content>
                <v-form class="pa-4">
                    <v-row>
                        <v-col cols="12">
                            <amount-input :disabled="submitting"
                                          :persistent-placeholder="true"
                                          :currency="goal ? goal.currency : ''"
                                          :show-currency="true"
                                          :label="tt('Amount')"
                                          :placeholder="tt('Amount')"
                                          v-model="amount" />
                        </v-col>
                        <v-col cols="12">
                            <v-select
                                item-title="name"
                                item-value="id"
                                persistent-placeholder
                                :disabled="submitting"
                                :label="isContribution ? tt('From Account') : tt('To Account')"
                                :placeholder="isContribution ? tt('From Account') : tt('To Account')"
                                :items="selectableAccounts"
                                :no-data-text="tt('No results')"
                                v-model="otherAccountId"
                            />
                        </v-col>
                        <v-col cols="12">
                            <v-text-field
                                type="text"
                                autocomplete="off"
                                persistent-placeholder
                                :disabled="submitting"
                                :label="tt('Comment')"
                                :placeholder="tt('Comment')"
                                v-model="comment"
                            />
                        </v-col>
                    </v-row>
                </v-form>

                <div class="d-flex justify-end pb-4 px-4">
                    <v-btn color="primary" :loading="submitting" :disabled="submitting"
                           @click="save">{{ tt('Save') }}</v-btn>
                </div>
            </template>
        </one-column-dialog-layout>
    </v-dialog>
</template>

<script setup lang="ts">
import OneColumnDialogLayout from '@/components/desktop/OneColumnDialogLayout.vue';
import AmountInput from '@/components/desktop/AmountInput.vue';

import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useSavingsGoalsStore } from '@/stores/savingsGoal.ts';

import { TransactionType } from '@/core/transaction.ts';
import { CategoryType } from '@/core/category.ts';
import type { SavingsGoal } from '@/models/savings_goal.ts';
import type { Account } from '@/models/account.ts';

import { getBrowserTimezoneOffsetMinutes } from '@/lib/datetime.ts';
import services from '@/lib/services.ts';

type OneColumnDialogLayoutType = InstanceType<typeof OneColumnDialogLayout>;

const { tt } = useI18n();

const desktopPageStore = useDesktopPageStore();
const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();
const transactionsStore = useTransactionsStore();
const savingsGoalsStore = useSavingsGoalsStore();

const showState = ref<boolean>(false);
const submitting = ref<boolean>(false);

const goal = ref<SavingsGoal | null>(null);
const isContribution = ref<boolean>(true);
const amount = ref<number>(0);
const otherAccountId = ref<string>('');
const comment = ref<string>('');

const dialogTitle = computed<string>(() => {
    if (!goal.value) {
        return '';
    }

    return isContribution.value ? tt('pageSpecific.savingsGoalDetailPage.addContribution') : tt('pageSpecific.savingsGoalDetailPage.addWithdrawal');
});

const selectableAccounts = computed(() => {
    const accounts: Account[] = [];

    for (const account of accountsStore.allPlainAccounts) {
        if (account.type === 1 && account.id !== (goal.value?.accountId || '')) {
            accounts.push(account);
        }
    }

    return accounts;
});

function open(goalToOpen: SavingsGoal, contribution: boolean): void {
    goal.value = goalToOpen;
    isContribution.value = contribution;
    amount.value = 0;
    comment.value = '';
    otherAccountId.value = selectableAccounts.value.length ? selectableAccounts.value[0]!.id : '';
    showState.value = true;
}

function cancel(): void {
    showState.value = false;
}

function findFirstTransferCategoryId(): string {
    const transferCategories = transactionCategoriesStore.allTransactionCategories[CategoryType.Transfer.type];

    if (!transferCategories || transferCategories.length < 1) {
        return '';
    }

    for (const category of transferCategories) {
        if (category.hidden) {
            continue;
        }

        if (category.subCategories && category.subCategories.length > 0) {
            for (const subCategory of category.subCategories) {
                if (!subCategory.hidden) {
                    return subCategory.id;
                }
            }
        }
    }

    return '';
}

function save(): void {
    if (!goal.value) {
        return;
    }

    if (!amount.value || amount.value <= 0) {
        desktopPageStore.addToast(tt('pageSpecific.savingsGoalEditPage.inputTargetAmount'));
        return;
    }

    if (!otherAccountId.value) {
        desktopPageStore.addToast(tt('pageSpecific.savingsGoalDetailPage.selectAccount'));
        return;
    }

    const transferCategoryId = findFirstTransferCategoryId();

    if (!transferCategoryId) {
        desktopPageStore.addToast(tt('pageSpecific.savingsGoalDetailPage.noTransferCategory'));
        return;
    }

    submitting.value = true;

    const currentUnixTime = Math.floor(Date.now() / 1000);

    services.addTransaction({
        type: TransactionType.Transfer,
        categoryId: transferCategoryId,
        time: currentUnixTime,
        utcOffset: getBrowserTimezoneOffsetMinutes(currentUnixTime),
        sourceAccountId: isContribution.value ? otherAccountId.value : goal.value.accountId,
        destinationAccountId: isContribution.value ? goal.value.accountId : otherAccountId.value,
        sourceAmount: amount.value,
        destinationAmount: amount.value,
        hideAmount: false,
        tagIds: [],
        pictureIds: [],
        comment: comment.value,
        savingsGoalId: goal.value.id,
        clientSessionId: 'sgt_' + Date.now().toString(36) + '_' + Math.random().toString(36).substring(2, 10)
    }).then(response => {
        const data = response.data;

        if (!data || !data.success || !data.result) {
            submitting.value = false;
            desktopPageStore.addToast(tt('pageSpecific.savingsGoalDetailPage.unableToAddContribution'));
            return;
        }

        transactionsStore.updateStoreInvalidState({
            reconciliationStatement: true,
            accountList: true,
            overview: true,
            statistics: true,
            explorer: true
        });

        return savingsGoalsStore.loadAllSavingsGoals({ force: true }).then(() => {
            submitting.value = false;
            showState.value = false;
        });
    }).catch(error => {
        submitting.value = false;

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

defineExpose({
    open: open
});
</script>
