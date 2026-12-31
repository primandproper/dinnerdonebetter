//
//  PerformRecipeViewModel+PreCook.swift
//  ios
//
//  What the pre-cook menu covers: only what is still to be done in this sitting.
//

import Foundation
import SwiftProtobuf

extension PerformRecipeViewModel {
  /// Prep that has to be finished well beforehand is one sitting; the rest is another.
  enum Sitting: String {
    case prepAhead
    case cooking
  }

  private var unfinishedPrepAhead: Mealplanning_RecipePrepTask? {
    guard isLocal, let recipe else { return nil }
    return prepTasks.first { task in
      guard task.minTimeBufferBeforeRecipeInSeconds > 0 else { return false }
      let steps = Set(task.taskSteps.map(\.belongsToRecipeStep))
      return (recipe.associatedRecipes + [recipe]).contains { owner in
        owner.steps.contains {
          steps.contains($0.id) && !isStepCompleted(recipeID: owner.id, stepID: $0.id)
        }
      }
    }
  }

  var sitting: Sitting { unfinishedPrepAhead == nil ? .cooking : .prepAhead }

  /// The prep this sitting is for, or nil when it is for the recipe itself.
  var sittingName: String? { unfinishedPrepAhead?.name }

  /// The recipe with only its unfinished steps.
  var remainingRecipe: Mealplanning_Recipe {
    recipeKeepingSteps { !isStepCompleted(recipeID: $0, stepID: $1) }
  }

  /// The recipe with only the unfinished steps that belong to this sitting.
  var sittingRecipe: Mealplanning_Recipe {
    recipeKeepingSteps {
      !isStepCompleted(recipeID: $0, stepID: $1) && !isWaitingOnPrep(stepID: $1)
    }
  }

  private func recipeKeepingSteps(
    where keep: (_ recipeID: String, _ stepID: String) -> Bool
  ) -> Mealplanning_Recipe {
    guard var result = recipe else { return Mealplanning_Recipe() }
    result.steps = result.steps.filter { keep(result.id, $0.id) }
    result.associatedRecipes = result.associatedRecipes.map { associated in
      var associated = associated
      associated.steps = associated.steps.filter { keep(associated.id, $0.id) }
      return associated
    }
    return result
  }

  /// Clean hands don't last from one sitting to the next.
  var handsWashedThisSitting: Bool {
    get { handsWashedSitting == sitting }
    set { handsWashedSitting = newValue ? sitting : nil }
  }

  /// Equipment used in one sitting has to be found, and clean, again in the next.
  var checkedEquipmentThisSitting: Set<String> {
    get {
      let prefix = "\(sitting.rawValue):"
      return Set(
        checkedEquipment.filter { $0.hasPrefix(prefix) }.map { String($0.dropFirst(prefix.count)) })
    }
    set {
      let prefix = "\(sitting.rawValue):"
      checkedEquipment = checkedEquipment.filter { !$0.hasPrefix(prefix) }
        .union(newValue.map { prefix + $0 })
    }
  }
}
