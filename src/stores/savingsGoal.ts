import { ref, computed } from 'vue';
import { defineStore } from 'pinia';

import { type BeforeResolveFunction, itemAndIndex } from '@/core/base.ts';

import {
    type SavingsGoalNewDisplayOrderRequest,
    SavingsGoal
} from '@/models/savings_goal.ts';

import { isEquals } from '@/lib/common.ts';

import logger from '@/lib/logger.ts';
import services from '@/lib/services.ts';

export const useSavingsGoalsStore = defineStore('savingsGoals', () => {
    let loadingPromise: Promise<SavingsGoal[]> | null = null;

    const allSavingsGoals = ref<SavingsGoal[]>([]);
    const allSavingsGoalsMap = ref<Record<string, SavingsGoal>>({});
    const savingsGoalListStateInvalid = ref<boolean>(true);

    const allActiveSavingsGoals = computed<SavingsGoal[]>(() => {
        const activeGoals: SavingsGoal[] = [];

        for (const goal of allSavingsGoals.value) {
            if (!goal.archived) {
                activeGoals.push(goal);
            }
        }

        return activeGoals;
    });

    const allArchivedSavingsGoals = computed<SavingsGoal[]>(() => {
        const archivedGoals: SavingsGoal[] = [];

        for (const goal of allSavingsGoals.value) {
            if (goal.archived) {
                archivedGoals.push(goal);
            }
        }

        return archivedGoals;
    });

    const allAvailableSavingsGoalsCount = computed<number>(() => allSavingsGoals.value.length);

    function loadSavingsGoalList(goals: SavingsGoal[]): void {
        allSavingsGoals.value = goals;
        allSavingsGoalsMap.value = {};

        for (const goal of goals) {
            allSavingsGoalsMap.value[goal.id] = goal;
        }
    }

    function addGoalToSavingsGoalList(goal: SavingsGoal): void {
        allSavingsGoals.value.push(goal);
        allSavingsGoalsMap.value[goal.id] = goal;
    }

    function updateGoalInSavingsGoalList(goal: SavingsGoal): void {
        for (const [savingsGoal, index] of itemAndIndex(allSavingsGoals.value)) {
            if (savingsGoal.id === goal.id) {
                allSavingsGoals.value.splice(index, 1, goal);
                break;
            }
        }

        allSavingsGoalsMap.value[goal.id] = goal;
    }

    function updateGoalStatusInSavingsGoalList({ goal, archived }: { goal: SavingsGoal, archived: boolean }): void {
        if (allSavingsGoalsMap.value[goal.id]) {
            allSavingsGoalsMap.value[goal.id]!.archived = archived;
        }
    }

    function removeGoalFromSavingsGoalList(goal: SavingsGoal): void {
        for (const [savingsGoal, index] of itemAndIndex(allSavingsGoals.value)) {
            if (savingsGoal.id === goal.id) {
                allSavingsGoals.value.splice(index, 1);
                break;
            }
        }

        if (allSavingsGoalsMap.value[goal.id]) {
            delete allSavingsGoalsMap.value[goal.id];
        }
    }

    function sortGoalDisplayOrderByName(desc: boolean): boolean {
        const oldGoals: SavingsGoal[] = [...allSavingsGoals.value];

        if (!desc) {
            allSavingsGoals.value.sort((a, b) => a.name.localeCompare(b.name, undefined, { // asc
                numeric: true,
                sensitivity: 'base'
            }));
        } else {
            allSavingsGoals.value.sort((a, b) => b.name.localeCompare(a.name, undefined, { // desc
                numeric: true,
                sensitivity: 'base'
            }));
        }

        const isOrderChanged = !isEquals(oldGoals, allSavingsGoals.value);

        if (!isOrderChanged) {
            return false;
        }

        if (!savingsGoalListStateInvalid.value) {
            updateSavingsGoalListInvalidState(true);
        }

        return true;
    }

    function updateSavingsGoalListInvalidState(invalidState: boolean): void {
        savingsGoalListStateInvalid.value = invalidState;
    }

    function resetSavingsGoals(): void {
        loadingPromise = null;
        allSavingsGoals.value = [];
        allSavingsGoalsMap.value = {};
        savingsGoalListStateInvalid.value = true;
    }

    function loadAllSavingsGoals({ force }: { force?: boolean }): Promise<SavingsGoal[]> {
        if (loadingPromise) {
            return loadingPromise;
        }

        if (!force && !savingsGoalListStateInvalid.value) {
            return new Promise((resolve) => {
                resolve(allSavingsGoals.value);
            });
        }

        const currentPromise = loadingPromise = new Promise((resolve, reject) => {
            services.getAllSavingsGoals().then(response => {
                if (!loadingPromise || loadingPromise !== currentPromise) {
                    logger.error('loadingPromise is invalid after retrieving savings goal list');
                    reject({ message: 'Unable to retrieve savings goal list' });
                    return;
                }

                if (!response) {
                    loadingPromise = null;
                    reject({ message: 'Unable to retrieve savings goal list' });
                    return;
                }

                const data = response.data;

                if (!data || !data.success || !data.result) {
                    loadingPromise = null;
                    reject({ message: 'Unable to retrieve savings goal list' });
                    return;
                }

                if (savingsGoalListStateInvalid.value) {
                    updateSavingsGoalListInvalidState(false);
                }

                const savingsGoals = SavingsGoal.ofMulti(data.result);

                if (force && data.result && isEquals(allSavingsGoals.value, savingsGoals)) {
                    loadingPromise = null;
                    reject({ message: 'Savings goal list is up to date', isUpToDate: true });
                    return;
                }

                loadSavingsGoalList(savingsGoals);
                loadingPromise = null;

                resolve(savingsGoals);
            }).catch(error => {
                if (loadingPromise === currentPromise) {
                    loadingPromise = null;
                }

                if (force) {
                    logger.error('failed to force load savings goal list', error);
                } else {
                    logger.error('failed to load savings goal list', error);
                }

                if (error.response && error.response.data && error.response.data.errorMessage) {
                    reject({ error: error.response.data });
                } else if (!error.processed) {
                    reject({ message: 'Unable to retrieve savings goal list' });
                } else {
                    reject(error);
                }
            });
        });

        return loadingPromise;
    }

    function saveSavingsGoal({ goal, beforeResolve }: { goal: SavingsGoal, beforeResolve?: BeforeResolveFunction }): Promise<SavingsGoal> {
        return new Promise((resolve, reject) => {
            let promise;

            if (!goal.id) {
                promise = services.addSavingsGoal(goal.toCreateRequest(generateClientSessionId()));
            } else {
                promise = services.modifySavingsGoal(goal.toModifyRequest());
            }

            promise.then(response => {
                const data = response.data;

                if (!data || !data.success || !data.result) {
                    if (!goal.id) {
                        reject({ message: 'Unable to add savings goal' });
                    } else {
                        reject({ message: 'Unable to save savings goal' });
                    }
                    return;
                }

                const savingsGoal = SavingsGoal.of(data.result);

                if (beforeResolve) {
                    beforeResolve(() => {
                        if (!goal.id) {
                            addGoalToSavingsGoalList(savingsGoal);
                        } else {
                            updateGoalInSavingsGoalList(savingsGoal);
                        }
                    });
                } else {
                    if (!goal.id) {
                        addGoalToSavingsGoalList(savingsGoal);
                    } else {
                        updateGoalInSavingsGoalList(savingsGoal);
                    }
                }

                resolve(savingsGoal);
            }).catch(error => {
                logger.error('failed to save savings goal', error);

                if (error.response && error.response.data && error.response.data.errorMessage) {
                    reject({ error: error.response.data });
                } else if (!error.processed) {
                    if (!goal.id) {
                        reject({ message: 'Unable to add savings goal' });
                    } else {
                        reject({ message: 'Unable to save savings goal' });
                    }
                } else {
                    reject(error);
                }
            });
        });
    }

    function archiveSavingsGoal({ goal, archived }: { goal: SavingsGoal, archived: boolean }): Promise<boolean> {
        return new Promise((resolve, reject) => {
            services.archiveSavingsGoal({
                id: goal.id,
                archived: archived
            }).then(response => {
                const data = response.data;

                if (!data || !data.success || !data.result) {
                    if (archived) {
                        reject({ message: 'Unable to archive this savings goal' });
                    } else {
                        reject({ message: 'Unable to unarchive this savings goal' });
                    }
                    return;
                }

                updateGoalStatusInSavingsGoalList({ goal, archived });

                resolve(data.result);
            }).catch(error => {
                logger.error('failed to change savings goal archived status', error);

                if (error.response && error.response.data && error.response.data.errorMessage) {
                    reject({ error: error.response.data });
                } else if (!error.processed) {
                    if (archived) {
                        reject({ message: 'Unable to archive this savings goal' });
                    } else {
                        reject({ message: 'Unable to unarchive this savings goal' });
                    }
                } else {
                    reject(error);
                }
            });
        });
    }

    function changeGoalDisplayOrder({ goalId, from, to }: { goalId: string, from: number, to: number }): Promise<void> {
        return new Promise((resolve, reject) => {
            const currentGoal = allSavingsGoalsMap.value[goalId];

            if (!currentGoal || !allSavingsGoals.value[to]) {
                reject({ message: 'Unable to move savings goal' });
                return;
            }

            if (!savingsGoalListStateInvalid.value) {
                updateSavingsGoalListInvalidState(true);
            }

            allSavingsGoals.value.splice(to, 0, allSavingsGoals.value.splice(from, 1)[0] as SavingsGoal);

            resolve();
        });
    }

    function updateSavingsGoalDisplayOrders(): Promise<boolean> {
        const newDisplayOrders: SavingsGoalNewDisplayOrderRequest[] = [];

        for (const [savingsGoal, index] of itemAndIndex(allSavingsGoals.value)) {
            newDisplayOrders.push({
                id: savingsGoal.id,
                displayOrder: index + 1
            });
        }

        return new Promise((resolve, reject) => {
            services.moveSavingsGoal({
                newDisplayOrders: newDisplayOrders
            }).then(response => {
                const data = response.data;

                if (!data || !data.success || !data.result) {
                    reject({ message: 'Unable to move savings goal' });
                    return;
                }

                loadAllSavingsGoals({ force: false }).finally(() => {
                    if (savingsGoalListStateInvalid.value) {
                        updateSavingsGoalListInvalidState(false);
                    }

                    resolve(data.result);
                });
            }).catch(error => {
                logger.error('failed to save savings goals display order', error);

                if (error.response && error.response.data && error.response.data.errorMessage) {
                    reject({ error: error.response.data });
                } else if (!error.processed) {
                    reject({ message: 'Unable to move savings goal' });
                } else {
                    reject(error);
                }
            });
        });
    }

    function deleteSavingsGoal({ goal, beforeResolve }: { goal: SavingsGoal, beforeResolve?: BeforeResolveFunction }): Promise<boolean> {
        return new Promise((resolve, reject) => {
            services.deleteSavingsGoal({
                id: goal.id
            }).then(response => {
                const data = response.data;

                if (!data || !data.success || !data.result) {
                    reject({ message: 'Unable to delete this savings goal' });
                    return;
                }

                if (beforeResolve) {
                    beforeResolve(() => {
                        removeGoalFromSavingsGoalList(goal);
                    });
                } else {
                    removeGoalFromSavingsGoalList(goal);
                }

                resolve(data.result);
            }).catch(error => {
                logger.error('failed to delete savings goal', error);

                if (error.response && error.response.data && error.response.data.errorMessage) {
                    reject({ error: error.response.data });
                } else if (!error.processed) {
                    reject({ message: 'Unable to delete this savings goal' });
                } else {
                    reject(error);
                }
            });
        });
    }

    return {
        // states
        allSavingsGoals,
        allSavingsGoalsMap,
        savingsGoalListStateInvalid,
        // computed states
        allActiveSavingsGoals,
        allArchivedSavingsGoals,
        allAvailableSavingsGoalsCount,
        // functions
        sortGoalDisplayOrderByName,
        updateSavingsGoalListInvalidState,
        resetSavingsGoals,
        loadAllSavingsGoals,
        saveSavingsGoal,
        archiveSavingsGoal,
        changeGoalDisplayOrder,
        updateSavingsGoalDisplayOrders,
        deleteSavingsGoal
    }
});

function generateClientSessionId(): string {
    return 'sg_' + Date.now().toString(36) + '_' + Math.random().toString(36).substring(2, 10);
}
