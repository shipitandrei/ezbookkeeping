<template>
    <f7-page @page:afterin="onPageAfterIn">
        <f7-navbar :class="{ 'disabled': saving }">
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="editGoalId ? tt('Edit Savings Goal') : tt('Add Savings Goal')"></f7-nav-title>
        </f7-navbar>

        <f7-block strong class="savings-goal-edit-amount-block" :class="{ 'disabled': saving }">
            <div class="ebk-large-amount display-flex justify-content-center align-items-baseline">
                <div>{{ goalTargetAmountDisplay }}</div>
            </div>
            <div class="savings-goal-edit-currency text-color-gray text-align-center">{{ currentGoal.currency }}</div>
        </f7-block>

        <f7-list form strong inset dividers :class="{ 'disabled': saving }">
            <f7-list-input
                type="text"
                autocomplete="off"
                clear-button
                :label="tt('Savings Goal Name')"
                :placeholder="tt('pageSpecific.savingsGoalEditPage.inputSavingsGoalName')"
                v-model:value="currentGoal.name"
            ></f7-list-input>

            <f7-list-input
                type="textarea"
                :label="tt('Description')"
                :placeholder="tt('pageSpecific.savingsGoalEditPage.inputDescription')"
                v-model:value="currentGoal.description"
            ></f7-list-input>

            <f7-list-item
                link="#" no-chevron
                class="list-item-with-header-and-title"
                :header="tt('pageSpecific.savingsGoalEditPage.targetAmount')"
                :title="goalTargetAmountDisplay"
                @click="showTargetAmountSheet = true"
            >
                <number-pad-sheet :min-value="1"
                                  :max-value="TRANSACTION_MAX_AMOUNT"
                                  :currency="currentGoal.currency"
                                  v-model:show="showTargetAmountSheet"
                                  v-model="currentGoal.numericTargetAmount"
                ></number-pad-sheet>
            </f7-list-item>

            <f7-list-item
                link="#" no-chevron
                class="list-item-with-header-and-title"
                :header="tt('pageSpecific.savingsGoalEditPage.initialSavedAmount')"
                :footer="!editGoalId ? tt('pageSpecific.savingsGoalEditPage.initialAmountFromAccountTip') : ''"
                :title="goalInitialAmountDisplay"
                @click="showInitialAmountSheet = true"
            >
                <number-pad-sheet :min-value="0"
                                  :max-value="TRANSACTION_MAX_AMOUNT"
                                  :currency="currentGoal.currency"
                                  v-model:show="showInitialAmountSheet"
                                  v-model="currentGoal.numericInitialAmount"
                ></number-pad-sheet>
            </f7-list-item>

            <f7-list-item
                class="list-item-with-header-and-title"
                :header="tt('Currency')"
                :link="editGoalId ? null : '#'"
                :title="currentGoal.currency"
                v-if="!editGoalId"
                @click="showCurrencySheet = true"
            >
                <list-item-selection-popup value-type="item"
                                           key-field="currency" value-field="currency"
                                           title-field="displayName"
                                           :title="tt('Currency')"
                                           :enable-filter="true"
                                           :filter-placeholder="tt('Currency')"
                                           :filter-no-items-text="tt('No results')"
                                           :items="allCurrencies"
                                           v-model:show="showCurrencySheet"
                                           v-model="currentGoal.currency">
                </list-item-selection-popup>
            </f7-list-item>

            <f7-list-item
                class="list-item-with-header-and-title"
                :header="tt('pageSpecific.savingsGoalEditPage.linkedAccount')"
                link="#"
                :title="linkedAccountName"
                @click="showAccountSheet = true"
            >
                <list-item-selection-popup value-type="item"
                                           key-field="id" value-field="id"
                                           title-field="name"
                                           :title="tt('pageSpecific.savingsGoalEditPage.linkedAccount')"
                                           :enable-filter="true"
                                           :filter-placeholder="tt('pageSpecific.savingsGoalEditPage.linkedAccount')"
                                           :filter-no-items-text="tt('No results')"
                                           :items="selectableAccounts"
                                           v-model:show="showAccountSheet"
                                           v-model="currentGoal.accountId"
                                           >                </list-item-selection-popup>
            </f7-list-item>

            <f7-list-item
                class="list-item-with-header-and-title"
                :header="tt('pageSpecific.savingsGoalEditPage.targetDate')"
                link="#"
                :title="targetDateDisplay"
                @click="showTargetDateSheet = true"
            >
                <date-selection-sheet :title="tt('pageSpecific.savingsGoalEditPage.targetDate')"
                                       v-model:show="showTargetDateSheet"
                                       v-model="targetDateValue">
                </date-selection-sheet>
            </f7-list-item>
        </f7-list>

        <f7-block class="display-flex justify-content-center" :class="{ 'disabled': saving }">
            <f7-button class="w-100" large fill color="primary" :class="{ 'disabled': saving }" @click="save">{{ tt('Save') }}</f7-button>
        </f7-block>
    </f7-page>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import type { Router } from 'framework7/types';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents, showLoading, hideLoading } from '@/lib/ui/mobile.ts';

import { useUserStore } from '@/stores/user.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useSavingsGoalsStore } from '@/stores/savingsGoal.ts';

import type { TextualYearMonthDay } from '@/core/datetime.ts';
import type { LocalizedCurrencyInfo } from '@/core/currency.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';

import { SavingsGoal } from '@/models/savings_goal.ts';
import type { Account } from '@/models/account.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import {
    getLocalDateFromYearDashMonthDashDay,
    getGregorianCalendarYearAndMonthFromLocalDate,
    getUnixTimeFromLocalDatetime,
    getLocalDatetimeFromUnixTime,
    parseDateTimeFromUnixTimeWithTimezoneOffset,
    getTimezoneOffsetMinutes
} from '@/lib/datetime.ts';

const props = defineProps<{
    f7route: Router.Route;
    f7router: Router.Router;
}>();

const { tt, getAllCurrencies, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToLongDate } = useI18n();
const { showToast, routeBackOnError } = useI18nUIComponents();

const userStore = useUserStore();
const accountsStore = useAccountsStore();
const savingsGoalsStore = useSavingsGoalsStore();

const editGoalId = ref<string>('');
const saving = ref<boolean>(false);
const loadingError = ref<unknown | null>(null);

const showTargetAmountSheet = ref<boolean>(false);
const showInitialAmountSheet = ref<boolean>(false);
const showCurrencySheet = ref<boolean>(false);
const showAccountSheet = ref<boolean>(false);
const showTargetDateSheet = ref<boolean>(false);

const currentGoal = ref<SavingsGoal>(SavingsGoal.createNewGoal());
const initialAmountAutoFilledValue = ref<number>(0);
const targetDateValue = ref<TextualYearMonthDay | ''>('');

const allCurrencies = computed<LocalizedCurrencyInfo[]>(() => getAllCurrencies());
const selectableAccounts = computed<Account[]>(() => {
    const accounts: Account[] = [];

    for (const account of accountsStore.allPlainAccounts) {
        if (account.type === 1) { // single account
            accounts.push(account);
        }
    }

    return accounts;
});
const linkedAccountName = computed<string>(() => {
    const account = accountsStore.allAccountsMap[currentGoal.value.accountId];
    return account ? account.name : tt('pageSpecific.savingsGoalEditPage.selectLinkedAccount');
});
const goalTargetAmountDisplay = computed<string>(() => formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(currentGoal.value.numericTargetAmount), currentGoal.value.currency || userStore.currentUserDefaultCurrency));
const goalInitialAmountDisplay = computed<string>(() => formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(currentGoal.value.numericInitialAmount), currentGoal.value.currency || userStore.currentUserDefaultCurrency));
const targetDateDisplay = computed<string>(() => {
    if (!targetDateValue.value) {
        return tt('pageSpecific.savingsGoalEditPage.noTargetDate');
    }

    const date = getLocalDateFromYearDashMonthDashDay(targetDateValue.value);

    if (!date) {
        return tt('pageSpecific.savingsGoalEditPage.noTargetDate');
    }

    return formatDateTimeToLongDate(parseDateTimeFromUnixTimeWithTimezoneOffset(getUnixTimeFromLocalDatetime(date), getTimezoneOffsetMinutes(getUnixTimeFromLocalDatetime(date))));
});

function init(): void {
    const query = props.f7route.query;

    if (query['id']) {
        editGoalId.value = query['id'];
    }

    initialAmountAutoFilledValue.value = 0;

    savingsGoalsStore.loadAllSavingsGoals({ force: false }).then(() => {
        if (editGoalId.value) {
            const goal = savingsGoalsStore.allSavingsGoalsMap[editGoalId.value];

            if (goal) {
                currentGoal.value = goal.clone();
                targetDateValue.value = goal.targetDate ? unixTimeToTextualDate(goal.targetDate) : '';
            } else {
                props.f7router.back();
            }
        }
    }).catch(error => {
        if (!error.processed) {
            showToast(error.message || error);
        }

        if (editGoalId.value) {
            props.f7router.back();
        }
    });

    accountsStore.loadAllAccounts({ force: false }).then(() => {
        if (!editGoalId.value && !currentGoal.value.accountId) {
            const firstAccount = selectableAccounts.value[0];

            if (firstAccount) {
                currentGoal.value.accountId = firstAccount.id;
                currentGoal.value.currency = firstAccount.currency;
            }
        }
    }).catch(error => {
        if (!error.processed) {
            showToast(error.message || error);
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

function save(): void {
    if (!currentGoal.value.name || !currentGoal.value.name.trim()) {
        showToast(tt('pageSpecific.savingsGoalEditPage.inputSavingsGoalName'));
        return;
    }

    if (!currentGoal.value.numericTargetAmount || currentGoal.value.numericTargetAmount <= 0) {
        showToast(tt('pageSpecific.savingsGoalEditPage.inputTargetAmount'));
        return;
    }

    if (!currentGoal.value.accountId) {
        showToast(tt('pageSpecific.savingsGoalEditPage.selectLinkedAccount'));
        return;
    }

    currentGoal.value.targetDate = textualDateToUnixTime(targetDateValue.value) > 0 ? textualDateToUnixTime(targetDateValue.value) : undefined;

    saving.value = true;
    showLoading(() => saving.value);

    savingsGoalsStore.saveSavingsGoal({
        goal: currentGoal.value
    }).then(() => {
        saving.value = false;
        hideLoading();
        props.f7router.back();
    }).catch(error => {
        saving.value = false;
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function onPageAfterIn(): void {
    init();
    routeBackOnError(props.f7router, loadingError);
}

</script>

<style>
.savings-goal-edit-currency {
    margin-top: 4px;
}
</style>
