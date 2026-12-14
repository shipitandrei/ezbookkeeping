<template>
    <v-row class="match-height">
        <v-col cols="12">
            <v-card>
                <template #title>
                    <div class="title-and-toolbar d-flex align-center">
                        <span>{{ tt('Savings Goals') }}</span>
                        <v-btn class="ms-3" color="default" variant="outlined"
                               :disabled="loading || updating" @click="add">{{ tt('Add') }}</v-btn>
                        <v-btn class="ms-3" color="primary" variant="tonal"
                               :disabled="loading || updating" @click="saveSortResult"
                               v-if="displayOrderModified">{{ tt('Save Display Order') }}</v-btn>
                        <v-btn density="compact" color="default" variant="text" class="ms-2"
                               :aria-label="tt('Refresh')" :icon="true" :disabled="loading || updating"
                               :loading="loading" @click="reload">
                            <template #loader>
                                <v-progress-circular indeterminate size="20"/>
                            </template>
                            <v-icon :icon="mdiRefresh" size="24" />
                            <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
                        </v-btn>
                        <v-spacer/>
                        <v-btn density="comfortable" color="default" variant="text" class="ms-2"
                               :aria-label="tt('More')" :disabled="loading || updating" :icon="true">
                            <v-icon :icon="mdiDotsVertical" />
                            <v-menu activator="parent">
                                <v-list>
                                    <v-list-item :prepend-icon="mdiEyeOutline"
                                                 :title="tt('pageSpecific.savingsGoalListPage.showArchivedGoals')"
                                                 v-if="!showArchived" @click="showArchived = true"></v-list-item>
                                    <v-list-item :prepend-icon="mdiEyeOffOutline"
                                                 :title="tt('pageSpecific.savingsGoalListPage.hideArchivedGoals')"
                                                 v-if="showArchived" @click="showArchived = false"></v-list-item>
                                    <v-divider class="my-2"/>
                                    <v-list-item :prepend-icon="mdiSortAlphabeticalAscending"
                                                 :disabled="!goals || goals.length < 2"
                                                 :title="tt('Sort by Name (A to Z)')"
                                                 @click="sortByName(false)"></v-list-item>
                                    <v-list-item :prepend-icon="mdiSortAlphabeticalDescending"
                                                 :disabled="!goals || goals.length < 2"
                                                 :title="tt('Sort by Name (Z to A)')"
                                                 @click="sortByName(true)"></v-list-item>
                                </v-list>
                            </v-menu>
                        </v-btn>
                    </div>
                </template>

                <v-table class="savings-goals-table table-striped" :hover="!loading" v-if="goals && goals.length > 0">
                    <thead>
                    <tr>
                        <th>
                            <div class="d-flex align-center">
                                <span>{{ tt('pageSpecific.savingsGoalListPage.goalTitle') }}</span>
                                <v-spacer/>
                                <span>{{ tt('pageSpecific.savingsGoalListPage.progress') }}</span>
                                <span class="ms-6">{{ tt('Operation') }}</span>
                            </div>
                        </th>
                    </tr>
                    </thead>

                    <tbody v-if="loading && noAvailableGoal">
                    <tr :key="itemIdx" v-for="itemIdx in [ 1, 2, 3, 4, 5 ]">
                        <td class="px-0">
                            <v-skeleton-loader type="text" :loading="true"></v-skeleton-loader>
                        </td>
                    </tr>
                    </tbody>

                    <tbody v-if="!loading && noAvailableGoal">
                    <tr>
                        <td>{{ tt('pageSpecific.savingsGoalListPage.noAvailableSavingsGoal') }}</td>
                    </tr>
                    </tbody>

                    <tbody v-if="!noAvailableGoal">
                    <tr class="savings-goals-table-row-goal" :key="goal.id"
                        v-for="goal in goals" v-show="showArchived || !goal.archived"
                        @mouseenter="hoveredGoalId = goal.id" @mouseleave="hoveredGoalId = ''">
                        <td>
                            <div class="d-flex align-center">
                                <div class="savings-goal-info flex-grow-1 cursor-pointer" @click="showDetail(goal)">
                                    <div class="d-flex align-center">
                                        <v-icon size="20" start :icon="goal.archived ? mdiArchiveOutline : mdiFlagOutline"/>
                                        <span class="savings-goal-name">{{ goal.name }}</span>
                                        <v-chip class="ms-2" size="x-small" color="secondary" v-if="goal.archived">{{ tt('Archived') }}</v-chip>
                                    </div>
                                    <div class="savings-goal-description text-medium-emphasis" v-if="goal.description">{{ goal.description }}</div>
                                    <div class="savings-goal-account text-medium-emphasis" v-if="goalAccountName(goal)">{{ goalAccountName(goal) }}</div>
                                </div>

                                <div class="savings-goal-progress cursor-pointer" @click="showDetail(goal)">
                                    <div class="d-flex align-center justify-space-between">
                                        <span class="text-medium-emphasis">{{ goalSavedAmount(goal) }}</span>
                                        <span class="text-medium-emphasis ms-4" v-if="goal.numericTargetAmount > 0">{{ tt('pageSpecific.savingsGoalListPage.of') }} {{ goalTargetAmount(goal) }}</span>
                                    </div>
                                    <v-progress-linear class="savings-goal-progressbar mt-1" rounded
                                                       :model-value="goal.completionPercent" color="primary"/>
                                    <div class="text-end text-medium-emphasis mt-1">{{ goal.completionPercent }}%</div>
                                </div>

                                <div class="savings-goal-operations">
                                    <template v-if="hoveredGoalId === goal.id && !loading">
                                        <v-btn class="px-2" color="default"
                                               density="comfortable" variant="text"
                                               :prepend-icon="mdiTrendingUp"
                                               @click="showContributionDialog(goal, true)">
                                            {{ tt('pageSpecific.savingsGoalDetailPage.addContribution') }}
                                        </v-btn>
                                        <v-btn class="px-2" color="default"
                                               density="comfortable" variant="text"
                                               :prepend-icon="mdiTrendingDown"
                                               @click="showContributionDialog(goal, false)">
                                            {{ tt('pageSpecific.savingsGoalDetailPage.addWithdrawal') }}
                                        </v-btn>
                                        <v-btn class="px-2" color="default"
                                               density="comfortable" variant="text"
                                               :prepend-icon="goal.archived ? mdiArchiveArrowUpOutline : mdiArchiveOutline"
                                               @click="archive(goal, !goal.archived)">
                                            {{ goal.archived ? tt('Unarchive') : tt('Archive') }}
                                        </v-btn>
                                        <v-btn class="px-2" color="default"
                                               density="comfortable" variant="text"
                                               :prepend-icon="mdiPencilOutline"
                                               @click="edit(goal)">
                                            {{ tt('Edit') }}
                                        </v-btn>
                                        <v-btn class="px-2" color="default"
                                               density="comfortable" variant="text"
                                               :prepend-icon="mdiDeleteOutline"
                                               @click="remove(goal)">
                                            {{ tt('Delete') }}
                                        </v-btn>
                                    </template>
                                </div>
                            </div>
                        </td>
                    </tr>
                    </tbody>
                </v-table>

                <v-table class="savings-goals-table" v-else-if="!loading">
                    <tbody>
                    <tr>
                        <td>{{ tt('pageSpecific.savingsGoalListPage.noAvailableSavingsGoal') }}</td>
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
import { useRouter } from 'vue-router';

import { useI18n } from '@/locales/helpers.ts';
import { useSavingsGoalListPageBase } from '@/views/base/savingsgoals/SavingsGoalListPageBase.ts';

import { useSavingsGoalsStore } from '@/stores/savingsGoal.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import type { SavingsGoal } from '@/models/savings_goal.ts';

import {
    mdiRefresh,
    mdiPencilOutline,
    mdiDeleteOutline,
    mdiEyeOutline,
    mdiEyeOffOutline,
    mdiFlagOutline,
    mdiArchiveOutline,
    mdiArchiveArrowUpOutline,
    mdiTrendingUp,
    mdiTrendingDown,
    mdiSortAlphabeticalAscending,
    mdiSortAlphabeticalDescending,
    mdiDotsVertical
} from '@mdi/js';

type EditDialogType = InstanceType<typeof SavingsGoalEditDialog>;
type ContributionDialogType = InstanceType<typeof SavingsGoalContributionDialog>;
type ConfirmDialogType = InstanceType<typeof ConfirmDialog>;

const { tt } = useI18n();

const {
    loading,
    showArchived,
    displayOrderModified,
    hasGoals,
    goalAccountName,
    goalSavedAmount,
    goalTargetAmount
} = useSavingsGoalListPageBase();

const router = useRouter();
const savingsGoalsStore = useSavingsGoalsStore();
const desktopPageStore = useDesktopPageStore();

const editDialog = useTemplateRef<EditDialogType>('editDialog');
const contributionDialog = useTemplateRef<ContributionDialogType>('contributionDialog');
const confirmDialog = useTemplateRef<ConfirmDialogType>('confirmDialog');

const updating = ref<boolean>(false);
const hoveredGoalId = ref<string>('');

const goals = computed<SavingsGoal[]>(() => savingsGoalsStore.allSavingsGoals);
const noAvailableGoal = computed<boolean>(() => !hasGoals.value);

function reload(): void {
    loading.value = true;

    savingsGoalsStore.loadAllSavingsGoals({
        force: true
    }).then(() => {
        loading.value = false;
        displayOrderModified.value = false;

        desktopPageStore.addToast('Savings goal list has been updated');
    }).catch(error => {
        loading.value = false;

        if (error && error.isUpToDate) {
            displayOrderModified.value = false;
        }

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function add(): void {
    editDialog.value?.open();
}

function edit(goal: SavingsGoal): void {
    editDialog.value?.open(goal);
}

function showDetail(goal: SavingsGoal): void {
    router.push('/savings_goals/detail?id=' + goal.id);
}

function showContributionDialog(goal: SavingsGoal, contribution: boolean): void {
    if (goal.archived) {
        desktopPageStore.addToast(tt('pageSpecific.savingsGoalDetailPage.cannotModifyArchivedGoal'));
        return;
    }

    contributionDialog.value?.open(goal, contribution);
}

function archive(goal: SavingsGoal, archived: boolean): void {
    updating.value = true;

    savingsGoalsStore.archiveSavingsGoal({
        goal: goal,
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

function remove(goal: SavingsGoal): void {
    confirmDialog.value?.open(tt('pageSpecific.savingsGoalListPage.deleteGoalConfirmTip')).then(() => {
        updating.value = true;

        savingsGoalsStore.deleteSavingsGoal({
            goal: goal
        }).then(() => {
            updating.value = false;
        }).catch(error => {
            updating.value = false;

            if (!error.processed) {
                desktopPageStore.addErrorToast(error);
            }
        });
    });
}

function sortByName(desc: boolean): void {
    const changed = savingsGoalsStore.sortGoalDisplayOrderByName(desc);

    if (changed) {
        displayOrderModified.value = true;
    }
}

function saveSortResult(): void {
    if (!displayOrderModified.value) {
        return;
    }

    loading.value = true;

    savingsGoalsStore.updateSavingsGoalDisplayOrders().then(() => {
        loading.value = false;
        displayOrderModified.value = false;
    }).catch(error => {
        loading.value = false;

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

savingsGoalsStore.loadAllSavingsGoals({
    force: false
}).then(() => {
    loading.value = false;
}).catch(error => {
    loading.value = false;

    if (!error.processed) {
        desktopPageStore.addErrorToast(error);
    }
});
</script>

<style>
.savings-goals-table-row-goal {
    .savings-goal-name {
        font-size: 0.95rem;
    }

    .savings-goal-description,
    .savings-goal-account {
        font-size: 0.8rem;
        margin-top: 2px;
    }

    .savings-goal-progress {
        width: 320px;
        max-width: 35%;
    }

    .savings-goal-progressbar {
        height: 8px;
    }

    .savings-goal-operations {
        min-width: 60px;
    }
}
</style>
