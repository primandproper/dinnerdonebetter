//
//  PerformRecipeViewModel+Progress.swift
//  ios
//

import Foundation
import SwiftProtobuf

extension PerformRecipeViewModel {
  /// True while a step has to wait for prep that must be finished well beforehand. Without
  /// this, "Preheat" looks ready on the day the dough is made, because it uses nothing.
  func isWaitingOnPrep(stepID: String) -> Bool {
    guard isLocal, let recipe else { return false }
    let tasks = prepTasks.filter { $0.minTimeBufferBeforeRecipeInSeconds > 0 }
    let prep = Set(tasks.flatMap(\.taskSteps).map(\.belongsToRecipeStep))
    guard !prep.contains(stepID) else { return false }
    return (recipe.associatedRecipes + [recipe]).contains { owner in
      owner.steps.contains {
        prep.contains($0.id) && !isStepCompleted(recipeID: owner.id, stepID: $0.id)
      }
    }
  }

  var progress: CookingProgress {
    CookingProgress(
      completedSteps: completedSteps,
      stepTimerStartTimes: stepTimerStartTimes,
      completedStepCompletionConditions: completedStepCompletionConditions,
      completedStepTimers: completedStepTimers,
      checkedIngredients: checkedIngredients,
      checkedEquipment: checkedEquipment,
      selectedIngredientOptions: selectedIngredientOptions,
      scale: scale
    )
  }

  /// Hands still need washing in a new sitting, so that is not restored.
  func restore(_ progress: CookingProgress) {
    guard let recipe else { return }
    // The file may have been edited since, so steps that are gone are dropped.
    let known = CookingProgress.stepKeys(in: recipe)
    completedSteps = progress.completedSteps.intersection(known)
    stepTimerStartTimes = progress.stepTimerStartTimes.filter { known.contains($0.key) }
    completedStepCompletionConditions = progress.completedStepCompletionConditions
    completedStepTimers = progress.completedStepTimers.intersection(known)
    checkedIngredients = progress.checkedIngredients
    checkedEquipment = progress.checkedEquipment
    selectedIngredientOptions = progress.selectedIngredientOptions
    scale = progress.scale
  }

  func startOver() {
    for key in stepTimerStartTimes.keys {
      StepTimerNotificationService.cancelNotification(stepKey: key)
    }
    restore(CookingProgress())
    handsWashedSitting = nil
  }
}
