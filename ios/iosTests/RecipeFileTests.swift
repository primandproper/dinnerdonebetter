//
//  RecipeFileTests.swift
//  iosTests
//
//  A recipe file has to be cookable with nothing but its own contents.
//

import Foundation
import Testing

@testable import ios

@MainActor
struct RecipeFileTests {
  /// Two recipes: "toast" uses the product of the embedded "butter" recipe.
  private func json(productID: String = "butter-product") -> Data {
    Data(
      """
      {"id": "toast", "name": "Toast",
       "steps": [{"id": "spread", "ingredients": [
         {"id": "i1", "name": "browned butter", "recipeStepProductId": "\(productID)"}]}],
       "prepTasks": [{"id": "ahead", "taskSteps": [{"belongsToRecipeStep": "brown"}]}],
       "associatedRecipes": [{"id": "butter", "steps": [
         {"id": "brown", "products": [{"id": "butter-product", "name": "browned butter"}]}]}]}
      """.utf8)
  }

  @Test("A step waits on the embedded recipe that feeds it")
  func embeddedRecipeIsAPrerequisite() throws {
    let recipe = try RecipeFile.decode(json())
    let viewModel = PerformRecipeViewModel(recipe: recipe, authManager: AuthenticationManager())
    viewModel.washHandsCompleted = true

    #expect(viewModel.categorizeStep(recipeID: "toast", stepID: "spread") == .forLater)
    viewModel.markAssociatedRecipeAsCompleted(associatedRecipe: recipe.associatedRecipes[0])
    #expect(viewModel.categorizeStep(recipeID: "toast", stepID: "spread") == .upNext)
  }

  @Test("Loading a local recipe never replaces it or reports a network error")
  func localRecipeIsNotFetched() async throws {
    let recipe = try RecipeFile.decode(json())
    let viewModel = PerformRecipeViewModel(recipe: recipe, authManager: AuthenticationManager())
    await viewModel.loadRecipe()
    await viewModel.loadMermaidDiagram()

    #expect(viewModel.recipe == recipe)
    #expect(viewModel.prepTasks.map(\.id) == ["ahead"])
    #expect(viewModel.errorMessage == nil)
    #expect(viewModel.mermaidError == nil)
  }

  @Test("A reference to a product nothing makes is refused")
  func danglingProduct() {
    #expect(throws: RecipeFile.LoadError.unknownProduct(step: "spread", productID: "nope")) {
      try RecipeFile.decode(json(productID: "nope"))
    }
  }

  @Test("Something that is not a recipe is refused")
  func notARecipe() {
    #expect(throws: RecipeFile.LoadError.notARecipe) { try RecipeFile.decode(Data("[]".utf8)) }
    #expect(throws: RecipeFile.LoadError.noSteps) { try RecipeFile.decode(Data("{}".utf8)) }
  }
}
