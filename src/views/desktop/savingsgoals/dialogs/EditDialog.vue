<template>
    <v-dialog width="640" :persistent="loading || submitting" v-model="showState">
        <one-column-dialog-layout :disabled="loading || submitting" :loading="loading"
                                  :title="tt(editGoalId ? 'Edit Savings Goal' : 'Add Savings Goal')" :cancel-button-title="tt('Cancel')"
                                  @cancel="cancel">
            <template #content>
                <v-form class="pa-4">
                    <v-row>
                        <v-col cols="12">
                            <v-text-field
                                type="text"
                                autocomplete="off"
                                persistent-placeholder
                                :disabled="loading || submitting"
                                :label="tt('Savings Goal Name')"
                                :placeholder="tt('Your savings goal name')"
                                v-model="currentGoal.name"
                            />
                        </v-col>
                        <v-col cols="12">
                            <v-text-field
                                type="text"
                                autocomplete="off"
                                persistent-placeholder
                                :disabled="loading || submitting"
                                :label="tt('Description')"
                                :placeholder="tt('Your savings goal description (optional)')"
                                v-model="currentGoal.description"
                            />
                        </v-col>
                        <v-col cols="12" md="6">
                            <amount-input :disabled="loading || submitting"
                                          :persistent-placeholder="true"
                                          :currency="currentGoal.currency"
                                          :show-currency="true"
                                          :label="tt('pageSpecific.savingsGoalEditPage.targetAmount')"
                                          :placeholder="tt('pageSpecific.savingsGoalEditPage.targetAmount')"
                                          v-model="currentGoal.numericTargetAmount" />
                        </v-col>
                        <v-col cols="12" md="6">
                            <amount-input :disabled="loading || submitting"
                                          :persistent-placeholder="true"
                                          :currency="currentGoal.currency"
                                          :show-currency="true"
                                          :label="tt('pageSpecific.savingsGoalEditPage.initialSavedAmount')"
                                          :placeholder="tt('pageSpecific.savingsGoalEditPage.initialSavedAmount')"
                                          v-model="currentGoal.numericInitialAmount" />
                        </v-col>
                        <v-col cols="12" md="6">
                            <currency-select :disabled="loading || submitting || !!editGoalId"
                                             :label="tt('Currency')"
                                             :placeholder="tt('Currency')"
                                             v-model="currentGoal.currency" />
                        </v-col>
                        <v-col cols="12" md="6">
                            <v-select
                                item-title="name"
                                item-value="id"
                                persistent-placeholder
                                :disabled="loading || submitting"
                                :label="tt('pageSpecific.savingsGoalEditPage.linkedAccount')"
                                :placeholder="tt('pageSpecific.savingsGoalEditPage.selectLinkedAccount')"
                                :items="selectableAccounts"
                                :no-data-text="tt('No results')"
                                v-model="currentGoal.accountId"
                            />
                        </v-col>
                        <v-col cols="12" md="6">
                            <v-text-field
                                type="date"
                                autocomplete="off"
                                persistent-placeholder
                                :disabled="loading || submitting"
                                :label="tt('pageSpecific.savingsGoalEditPage.targetDate')"
                                v-model="targetDateValue"
                                clearable
                            />
                        </v-col>
                    </v-row>
                </v-form>

                <div class="d-flex justify-end pb-4 px-4">
                    <v-btn color="primary" :loading="submitting" :disabled="loading || submitting"
                           @click="save">{{ tt('Save') }}</v-btn>
                </div>
            </template>
        </one-column-dialog-layout>
    </v-dialog>
</template>

<script setup lang="ts">
import OneColumnDialogLayout from '@/components/desktop/OneColumnDialogLayout.vue';
import AmountInput from '@/components/desktop/AmountInput.vue';
import CurrencySelect from '@/components/desktop/CurrencySelect.vue';

import { ref, computed, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useSavingsGoalsStore } from '@/stores/savingsGoal.ts';

import type { TextualYearMonthDay } from '@/core/datetime.ts';
import { SavingsGoal } from '@/models/savings_goal.ts';
import type { Account } from '@/models/account.ts';

import {
    getLocalDateFromYearDashMonthDashDay,
    getGregorianCalendarYearAndMonthFromLocalDate,
    getUnixTimeFromLocalDatetime,
    getLocalDatetimeFromUnixTime
} from '@/lib/datetime.ts';

const { tt } = useI18n();

const desktopPageStore = useDesktopPageStore();
const accountsStore = useAccountsStore();
const savingsGoalsStore = useSavingsGoalsStore();

const showState = ref<boolean>(false);
const loading = ref<boolean>(false);
const submitting = ref<boolean>(false);

const editGoalId = ref<string>('');
const currentGoal = ref<SavingsGoal>(SavingsGoal.createNewGoal());
const initialAmountAutoFilledValue = ref<number>(0);
const targetDateValue = ref<TextualYearMonthDay | ''>('');

const selectableAccounts = computed(() => {
    const accounts: Account[] = [];

    for (const account of accountsStore.allPlainAccounts) {
        if (account.type === 1) { // single account
            accounts.push(account);
        }
    }

    return accounts;
});

function open(goal?: SavingsGoal): void {
    initialAmountAutoFilledValue.value = 0;
    editGoalId.value = goal ? goal.id : '';
    targetDateValue.value = goal && goal.targetDate ? unixTimeToTextualDate(goal.targetDate) : '';

    if (goal) {
        currentGoal.value = goal.clone();
    } else {
        currentGoal.value = SavingsGoal.createNewGoal();

        if (!selectableAccounts.value.length) {
            accountsStore.loadAllAccounts({ force: false }).catch(() => {
                //
            }).finally(() => {
                const firstAccount = selectableAccounts.value[0];

                if (firstAccount) {
                    currentGoal.value.accountId = firstAccount.id;
                    currentGoal.value.currency = firstAccount.currency;
                }
            });
        } else {
            const firstAccount = selectableAccounts.value[0];

            if (firstAccount) {
                currentGoal.value.accountId = firstAccount.id;
                currentGoal.value.currency = firstAccount.currency;
            }
        }
    }

    showState.value = true;
}

function unixTimeToTextualDate(unixTime: number): TextualYearMonthDay | '' {
    const date = getLocalDatetimeFromUnixTime(unixTime);
    return getGregorianCalendarYearAndMonthFromLocalDate(date);
}

function textualDateToUnixTime(dateValue: TextualYearMonthDay | ''): number {
    if (!dateValue) {
        return 0;
    }

    const date = getLocalDateFromYearDashMonthDashDay(dateValue);

    if (!date) {
        return 0;
    }

    return getUnixTimeFromLocalDatetime(date);
}

function cancel(): void {
    showState.value = false;
}

function save(): void {
    if (!currentGoal.value.name || !currentGoal.value.name.trim()) {
        desktopPageStore.addToast(tt('pageSpecific.savingsGoalEditPage.inputSavingsGoalName'));
        return;
    }

    if (!currentGoal.value.numericTargetAmount || currentGoal.value.numericTargetAmount <= 0) {
        desktopPageStore.addToast(tt('pageSpecific.savingsGoalEditPage.inputTargetAmount'));
        return;
    }

    if (!currentGoal.value.accountId) {
        desktopPageStore.addToast(tt('pageSpecific.savingsGoalEditPage.selectLinkedAccount'));
        return;
    }

    currentGoal.value.targetDate = textualDateToUnixTime(targetDateValue.value) > 0 ? textualDateToUnixTime(targetDateValue.value) : undefined;

    submitting.value = true;

    savingsGoalsStore.saveSavingsGoal({
        goal: currentGoal.value
    }).then(() => {
        submitting.value = false;
        showState.value = false;
    }).catch(error => {
        submitting.value = false;

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

watch(() => currentGoal.value.accountId, (newAccountId) => {
    const account = accountsStore.allAccountsMap[newAccountId];

    if (account && !editGoalId.value) {
        currentGoal.value.currency = account.currency;

        if (currentGoal.value.numericInitialAmount === initialAmountAutoFilledValue.value) {
            const accountBalance = Math.max(0, account.numericBalance || 0);

            currentGoal.value.numericInitialAmount = accountBalance;
            initialAmountAutoFilledValue.value = accountBalance;
        }
    }
});

defineExpose({
    open: open
});
</script>
