<template>
    <f7-page :ptr="!sortable" @ptr:refresh="reload" @page:afterin="onPageAfterIn">
        <f7-navbar>
            <f7-nav-left :class="{ 'disabled': loading }" :back-link="tt('Back')" v-if="!sortable"></f7-nav-left>
            <f7-nav-left v-else-if="sortable">
                <f7-link icon-f7="xmark" :class="{ 'disabled': displayOrderSaving }" :aria-label="tt('Cancel')" @click="cancelSort"></f7-link>
            </f7-nav-left>
            <f7-nav-title :title="tt('Savings Goals')"></f7-nav-title>
            <f7-nav-right :class="{ 'navbar-compact-icons': true, 'disabled': loading }">
                <f7-link icon-f7="ellipsis" :class="{ 'disabled': !allSavingsGoalsCount || sortable }" :aria-label="tt('More')" @click="showMoreActionSheet = true"></f7-link>
                <f7-link icon-f7="plus" href="/savings_goals/add" :aria-label="tt('Add')" v-if="!sortable"></f7-link>
                <f7-link icon-f7="checkmark_alt" :class="{ 'disabled': displayOrderSaving || !displayOrderModified }" :aria-label="tt('Save')" @click="saveSortResult" v-else-if="sortable"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <div class="skeleton-text" v-if="loading">
            <f7-list strong inset dividers class="margin-vertical">
                <f7-list-item :key="itemIdx" v-for="itemIdx in [ 1, 2, 3 ]">
                    <template #media>
                        <f7-icon f7="flag_fill" class="text-color-primary"></f7-icon>
                    </template>
                    <template #title>
                        <span>Savings Goal Name</span>
                    </template>
                </f7-list-item>
            </f7-list>
        </div>

        <f7-list strong inset dividers class="margin-vertical" v-if="!loading && !hasGoals">
            <f7-list-item :title="tt('pageSpecific.savingsGoalListPage.noAvailableSavingsGoal')"></f7-list-item>
        </f7-list>

        <f7-list strong inset dividers sortable class="savings-goal-list margin-vertical"
                 :sortable-enabled="sortable"
                 v-if="!loading && hasGoals"
                 @sortable:sort="onSort">
            <f7-list-item class="savings-goal-list-item"
                          :id="'savings_goal_' + goal.id"
                          :link="!sortable ? '/savings_goals/detail?id=' + goal.id : null"
                          :key="goal.id"
                          v-for="goal in showingGoals"
            >
                <template #media>
                    <f7-icon f7="flag_fill" class="text-color-primary"></f7-icon>
                </template>

                <template #title>
                    <div class="savings-goal-list-content">
                        <div class="savings-goal-list-top">
                            <span class="savings-goal-list-name">{{ goal.name }}</span>
                            <span class="savings-goal-list-saved">{{ goalSavedAmount(goal) }}</span>
                        </div>
                        <div class="savings-goal-list-sub">
                            <span class="savings-goal-list-description" v-if="goal.description">{{ goal.description }}</span>
                            <span class="savings-goal-list-target" v-if="goal.numericTargetAmount > 0">{{ tt('pageSpecific.savingsGoalListPage.of') }} {{ goalTargetAmount(goal) }}</span>
                        </div>
                        <div class="savings-goal-list-bottom">
                            <f7-progressbar class="savings-goal-progressbar" :progress="goal.completionPercent"></f7-progressbar>
                            <span class="savings-goal-list-percent">{{ goal.completionPercent }}%</span>
                        </div>
                    </div>
                </template>

                <f7-swipeout-actions :left="textDirection === TextDirection.RTL"
                                     :right="textDirection === TextDirection.LTR"
                                     v-if="!sortable">
                    <f7-swipeout-button color="orange" close :text="tt('Edit')" @click="edit(goal)"></f7-swipeout-button>
                    <f7-swipeout-button color="gray" close :text="goal.archived ? tt('Unarchive') : tt('Archive')" @click="archive(goal, !goal.archived)"></f7-swipeout-button>
                    <f7-swipeout-button color="red" class="padding-horizontal" :aria-label="tt('Delete')" @click="remove(goal, false)">
                        <f7-icon f7="trash"></f7-icon>
                    </f7-swipeout-button>
                </f7-swipeout-actions>
            </f7-list-item>
        </f7-list>

        <f7-actions close-by-outside-click close-on-escape :opened="showMoreActionSheet" @actions:closed="showMoreActionSheet = false">
            <f7-actions-group>
                <f7-actions-button :class="{ 'disabled': allSavingsGoalsCount < 2 }" @click="setSortable()">{{ tt('Sort') }}</f7-actions-button>
                <f7-actions-button v-if="!showArchived" @click="showArchived = true">{{ tt('pageSpecific.savingsGoalListPage.showArchivedGoals') }}</f7-actions-button>
                <f7-actions-button v-else-if="showArchived" @click="showArchived = false">{{ tt('pageSpecific.savingsGoalListPage.hideArchivedGoals') }}</f7-actions-button>
                <f7-actions-button @click="sortByName(false)" :class="{ 'disabled': allSavingsGoalsCount < 2 }">{{ tt('Sort by Name (A to Z)') }}</f7-actions-button>
                <f7-actions-button @click="sortByName(true)" :class="{ 'disabled': allSavingsGoalsCount < 2 }">{{ tt('Sort by Name (Z to A)') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <f7-actions close-by-outside-click close-on-escape :opened="showDeleteActionSheet" @actions:closed="showDeleteActionSheet = false">
            <f7-actions-group>
                <f7-actions-label>{{ tt('pageSpecific.savingsGoalListPage.deleteGoalConfirmTip') }}</f7-actions-label>
                <f7-actions-button color="red" @click="remove(goalToDelete, true)">{{ tt('Delete') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>
    </f7-page>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import type { Router } from 'framework7/types';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents, showLoading, hideLoading } from '@/lib/ui/mobile.ts';
import { useSavingsGoalListPageBase } from '@/views/base/savingsgoals/SavingsGoalListPageBase.ts';

import { useSavingsGoalsStore } from '@/stores/savingsGoal.ts';

import { TextDirection } from '@/core/text.ts';
import type { SavingsGoal } from '@/models/savings_goal.ts';

import { onSwipeoutDeleted } from '@/lib/ui/mobile.ts';

const props = defineProps<{
    f7router: Router.Router;
}>();

const { tt, getCurrentLanguageTextDirection } = useI18n();
const { showToast, routeBackOnError } = useI18nUIComponents();

const {
    loading,
    showArchived,
    displayOrderModified,
    allSavingsGoalsCount,
    hasGoals,
    goalSavedAmount,
    goalTargetAmount
} = useSavingsGoalListPageBase();

const savingsGoalsStore = useSavingsGoalsStore();

const loadingError = ref<unknown | null>(null);
const sortable = ref<boolean>(false);
const goalToDelete = ref<SavingsGoal | null>(null);
const showMoreActionSheet = ref<boolean>(false);
const showDeleteActionSheet = ref<boolean>(false);
const displayOrderSaving = ref<boolean>(false);

const textDirection = computed<TextDirection>(() => getCurrentLanguageTextDirection());
const showingGoals = computed<SavingsGoal[]>(() => {
    if (showArchived.value) {
        return savingsGoalsStore.allSavingsGoals;
    } else {
        return savingsGoalsStore.allActiveSavingsGoals;
    }
});

function init(): void {
    loading.value = true;

    savingsGoalsStore.loadAllSavingsGoals({
        force: false
    }).then(() => {
        loading.value = false;
    }).catch(error => {
        if (error.processed) {
            loading.value = false;
        } else {
            loadingError.value = error;
            showToast(error.message || error);
        }
    });
}

function reload(done?: () => void): void {
    if (sortable.value) {
        done?.();
        return;
    }

    const force = !!done;

    savingsGoalsStore.loadAllSavingsGoals({
        force: force
    }).then(() => {
        done?.();

        if (force) {
            showToast('Savings goal list has been updated');
        }
    }).catch(error => {
        done?.();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function edit(goal: SavingsGoal): void {
    props.f7router.navigate('/savings_goals/edit?id=' + goal.id);
}

function archive(goal: SavingsGoal, archived: boolean): void {
    showLoading();

    savingsGoalsStore.archiveSavingsGoal({
        goal: goal,
        archived: archived
    }).then(() => {
        hideLoading();
    }).catch(error => {
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function remove(goal: SavingsGoal | null, confirm: boolean): void {
    if (!goal) {
        return;
    }

    if (!confirm) {
        goalToDelete.value = goal;
        showDeleteActionSheet.value = true;
        return;
    }

    showDeleteActionSheet.value = false;
    goalToDelete.value = null;
    showLoading();

    savingsGoalsStore.deleteSavingsGoal({
        goal: goal,
        beforeResolve: (done) => {
            onSwipeoutDeleted('savings_goal_' + goal.id, done);
        }
    }).then(() => {
        hideLoading();
    }).catch(error => {
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function setSortable(): void {
    if (sortable.value) {
        return;
    }

    showArchived.value = true;
    sortable.value = true;
    displayOrderModified.value = false;
}

function saveSortResult(): void {
    if (!displayOrderModified.value) {
        showArchived.value = false;
        sortable.value = false;
        return;
    }

    displayOrderSaving.value = true;
    showLoading();

    savingsGoalsStore.updateSavingsGoalDisplayOrders().then(() => {
        displayOrderSaving.value = false;
        hideLoading();

        showArchived.value = false;
        sortable.value = false;
        displayOrderModified.value = false;
    }).catch(error => {
        displayOrderSaving.value = false;
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function cancelSort(): void {
    if (!displayOrderModified.value) {
        showArchived.value = false;
        sortable.value = false;
        return;
    }

    displayOrderSaving.value = true;
    showLoading();

    savingsGoalsStore.loadAllSavingsGoals({
        force: false
    }).then(() => {
        displayOrderSaving.value = false;
        hideLoading();

        showArchived.value = false;
        sortable.value = false;
        displayOrderModified.value = false;
    }).catch(error => {
        displayOrderSaving.value = false;
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function sortByName(desc: boolean): void {
    const changed = savingsGoalsStore.sortGoalDisplayOrderByName(desc);

    if (changed) {
        displayOrderModified.value = true;
    }
}

function onSort(event: { el: { id: string }; from: number; to: number }): void {
    if (!event || !event.el || !event.el.id) {
        showToast('Unable to move savings goal');
        return;
    }

    const id = parseGoalIdFromDomId(event.el.id);

    if (!id) {
        showToast('Unable to move savings goal');
        return;
    }

    savingsGoalsStore.changeGoalDisplayOrder({
        goalId: id,
        from: event.from,
        to: event.to
    }).then(() => {
        displayOrderModified.value = true;
    }).catch(error => {
        showToast(error.message || error);
    });
}

function parseGoalIdFromDomId(domId: string): string | null {
    if (!domId || domId.indexOf('savings_goal_') !== 0) {
        return null;
    }

    return domId.substring(13); // savings_goal_
}

function onPageAfterIn(): void {
    if (savingsGoalsStore.savingsGoalListStateInvalid && !loading.value) {
        reload();
    }

    routeBackOnError(props.f7router, loadingError);
}

init();
</script>

<style>
.savings-goal-list-content {
    padding: 10px 0 12px;
}

.savings-goal-list-top,
.savings-goal-list-sub {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 12px;
}

.savings-goal-list-name {
    min-width: 0;
    overflow: hidden;
    font-size: 17px;
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.savings-goal-list-saved {
    font-size: 17px;
    font-weight: 700;
    color: var(--f7-theme-color);
    white-space: nowrap;
}

.savings-goal-list-sub {
    margin-top: 4px;
    font-size: 13px;
    color: var(--f7-list-item-footer-text-color);
}

.savings-goal-list-description,
.savings-goal-list-target {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.savings-goal-list-target {
    text-align: end;
}

.savings-goal-list-bottom {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 10px;
}

.savings-goal-list-bottom .savings-goal-progressbar {
    flex: 1;
    margin-top: 0;
}

.savings-goal-list-percent {
    min-width: 38px;
    font-size: 13px;
    font-weight: 700;
    color: var(--f7-theme-color);
    text-align: end;
}

.savings-goal-progressbar {
    height: 8px;
    border-radius: 4px;
}

.savings-goal-progressbar span {
    border-radius: 4px;
}
</style>
