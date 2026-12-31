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
         {"id": "i1", "name": "browned butter", "recipeStepProductId": "\(productID)"}]},
         {"id": "preheat"}],
       "prepTasks": [{"id": "ahead", "minTimeBufferBeforeRecipeInSeconds": 28800, "taskSteps": [{"belongsToRecipeStep": "brown"}]}],
       "associatedRecipes": [{"id": "butter", "steps": [
         {"id": "brown", "products": [{"id": "butter-product", "name": "browned butter"}]}]}]}
      """.utf8)
  }

  @Test("A step waits on the embedded recipe that feeds it")
  func embeddedRecipeIsAPrerequisite() throws {
    let recipe = try RecipeFile.decode(json())
    let viewModel = PerformRecipeViewModel(recipe: recipe, authManager: AuthenticationManager())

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

  // MARK: - Progress

  private func viewModel() throws -> PerformRecipeViewModel {
    let viewModel = PerformRecipeViewModel(
      recipe: try RecipeFile.decode(json()), authManager: AuthenticationManager())
    return viewModel
  }

  @Test("A step that uses nothing still waits for prep that has to be done well ahead")
  func bakingDayWaitsForPrep() throws {
    let viewModel = try viewModel()
    #expect(viewModel.categorizeStep(recipeID: "butter", stepID: "brown") == .upNext)
    #expect(viewModel.categorizeStep(recipeID: "toast", stepID: "preheat") == .forLater)

    viewModel.markStepComplete(recipeID: "butter", stepID: "brown")
    #expect(viewModel.categorizeStep(recipeID: "toast", stepID: "preheat") == .upNext)
  }

  @Test("Progress survives a relaunch")
  func progressRoundTrips() throws {
    let url = try temporaryFolder().appending(path: "nested/progress.json")
    let before = try viewModel()
    before.markStepComplete(recipeID: "butter", stepID: "brown")
    before.checkedIngredients = ["flour"]
    before.checkedEquipment = ["whisk"]
    before.scale = 2
    before.selectedIngredientOptions = ["salt": 1]
    before.stepTimerStartTimes = ["toast:spread": Date(timeIntervalSince1970: 1_000)]
    try before.progress.save(to: url)

    let after = try viewModel()
    after.restore(try #require(CookingProgress.load(from: url)))
    #expect(after.progress == before.progress)
    #expect(after.isStepCompleted(recipeID: "butter", stepID: "brown"))

    after.startOver()
    #expect(after.progress == CookingProgress())
  }

  @Test("Progress saved by another version of the app is still read")
  func progressFromAnotherVersion() throws {
    let url = try temporaryFolder().appending(path: "progress.json")
    try Data(#"{"completedSteps": ["butter:brown"], "retired": 1}"#.utf8).write(to: url)
    #expect(CookingProgress.load(from: url) == CookingProgress(completedSteps: ["butter:brown"]))
  }

  @Test("Progress on steps a file no longer has is dropped")
  func staleProgressIsDropped() throws {
    let viewModel = try viewModel()
    viewModel.restore(CookingProgress(completedSteps: ["toast:gone"]))
    #expect(viewModel.progress == CookingProgress())
  }

  // MARK: - Before cooking

  private func preCookStatus(_ viewModel: PerformRecipeViewModel) throws -> PreCookStatus {
    RecipePerformanceContentView(
      checkedIngredients: .constant(viewModel.checkedIngredients),
      checkedInstrumentsVessels: .constant(viewModel.checkedEquipmentThisSitting),
      isInstrumentsVesselsExpanded: .constant(false), isIngredientsExpanded: .constant(false),
      recipe: try #require(viewModel.recipe), viewModel: viewModel
    ).preCookStatus
  }

  @Test("The pre-cook menu covers this sitting, and starts over for the next one")
  func preCookFollowsTheSitting() throws {
    var recipe = try RecipeFile.decode(json())
    func add(_ id: String, to step: inout Mealplanning_RecipeStep) {
      var ingredient = Mealplanning_RecipeStepIngredient()
      ingredient.id = "use-\(id)"
      ingredient.index = 9
      ingredient.ingredient.id = id
      step.ingredients.append(ingredient)
      var vessel = Mealplanning_RecipeStepVessel()
      vessel.id = "use-pan"
      vessel.vessel.id = "pan"
      vessel.vessel.displayInSummaryLists = true
      step.vessels.append(vessel)
    }
    add("butter", to: &recipe.associatedRecipes[0].steps[0])
    add("bread", to: &recipe.steps[0])
    let viewModel = PerformRecipeViewModel(recipe: recipe, authManager: AuthenticationManager())

    // Bread is for later, so only butter counts now.
    var status = try preCookStatus(viewModel)
    #expect(status.summary == "Not ready: wash hands, 1 ingredient, 1 equipment")

    viewModel.handsWashedThisSitting = true
    viewModel.checkedIngredients = ["butter"]
    viewModel.checkedEquipmentThisSitting = ["pan"]
    #expect(try preCookStatus(viewModel).isReady)

    viewModel.markStepComplete(recipeID: "butter", stepID: "brown")
    status = try preCookStatus(viewModel)
    #expect(status.summary == "Not ready: wash hands, 1 ingredient, 1 equipment")

    // What is already on hand stays that way.
    viewModel.checkedIngredients.insert("bread")
    #expect(try preCookStatus(viewModel).ingredients.isDone)
  }

  @Test("None of the pre-cook menu is required to cook")
  func preCookIsOptional() throws {
    let viewModel = try viewModel()
    #expect(try !preCookStatus(viewModel).isReady)
    viewModel.toggleStep(recipeID: "butter", stepID: "brown")
    #expect(viewModel.isStepCompleted(recipeID: "butter", stepID: "brown"))
  }

  // MARK: - Library

  private func temporaryFolder() throws -> URL {
    let url = FileManager.default.temporaryDirectory.appending(path: UUID().uuidString)
    try FileManager.default.createDirectory(at: url, withIntermediateDirectories: true)
    return url
  }

  @Test("An added recipe is kept, replaced by a newer copy, and reopened after a relaunch")
  func libraryKeepsRecipes() throws {
    let suite = UUID().uuidString
    let defaults = try #require(UserDefaults(suiteName: suite))
    defer { defaults.removePersistentDomain(forName: suite) }
    let folder = try temporaryFolder()
    let download = try temporaryFolder().appending(path: "download.json")
    try json().write(to: download)
    try Data("[]".utf8).write(to: folder.appending(path: "other.json"))

    let library = RecipeLibrary(folder: folder, progressFolder: folder, defaults: defaults)
    library.add(contentsOf: download)
    library.add(contentsOf: download)
    #expect(library.entries.map(\.recipe.id) == ["toast"])
    #expect(library.openRecipe?.id == "toast")

    let relaunched = RecipeLibrary(folder: folder, progressFolder: folder, defaults: defaults)
    relaunched.resume()
    #expect(relaunched.openRecipe?.id == "toast")

    // Finished recipes are not reopened.
    let toast = try #require(relaunched.openRecipe)
    try CookingProgress(completedSteps: CookingProgress.stepKeys(in: toast))
      .save(to: relaunched.progressURL(for: toast))
    let finished = RecipeLibrary(folder: folder, progressFolder: folder, defaults: defaults)
    finished.resume()
    #expect(finished.openRecipe == nil)
    try FileManager.default.removeItem(at: relaunched.progressURL(for: toast))
    relaunched.closeRecipe()

    let closed = RecipeLibrary(folder: folder, progressFolder: folder, defaults: defaults)
    closed.resume()
    #expect(closed.openRecipe == nil)
  }

  @Test("A recipe ID can't point outside the progress folder")
  func recipeIDIsNotAPath() throws {
    var recipe = Mealplanning_Recipe()
    recipe.id = "../../escape"
    let folder = try temporaryFolder()
    let library = RecipeLibrary(folder: folder, progressFolder: folder)
    #expect(
      library.progressURL(for: recipe).deletingLastPathComponent().standardizedFileURL
        == folder.standardizedFileURL)
  }
}
