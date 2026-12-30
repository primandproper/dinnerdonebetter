//
//  RecipeFile.swift
//  ios
//
//  A recipe stored as a self-contained JSON file: the protobuf JSON form of
//  `Recipe`, with the recipes it draws on embedded in `associatedRecipes`.
//  Nothing in it has to be looked up, so it can be cooked from with no server.
//

import Foundation
import SwiftProtobuf

enum RecipeFile {
  enum LoadError: LocalizedError, Equatable {
    case unreadable
    case notARecipe
    case noSteps
    case duplicateID(String)
    case unknownProduct(step: String, productID: String)

    var errorDescription: String? {
      switch self {
      case .unreadable:
        return "The file couldn't be read."
      case .notARecipe:
        return "The file isn't a recipe."
      case .noSteps:
        return "The recipe has no steps."
      case .duplicateID(let id):
        return "The ID \"\(id)\" is used more than once."
      case .unknownProduct(let step, let productID):
        return "Step \"\(step)\" uses \"\(productID)\", which no step produces."
      }
    }
  }

  static func load(from url: URL) throws -> Mealplanning_Recipe {
    // Files opened in place or picked by the user are outside the sandbox.
    let isScoped = url.startAccessingSecurityScopedResource()
    defer { if isScoped { url.stopAccessingSecurityScopedResource() } }

    guard let data = try? Data(contentsOf: url) else { throw LoadError.unreadable }
    return try decode(data)
  }

  static func decode(_ data: Data) throws -> Mealplanning_Recipe {
    var options = JSONDecodingOptions()
    options.ignoreUnknownFields = true
    guard let recipe = try? Mealplanning_Recipe(jsonUTF8Data: data, options: options) else {
      throw LoadError.notARecipe
    }
    try validate(recipe)
    return recipe
  }

  /// The cooking screen tracks progress by ID and orders steps by which product feeds
  /// which step. A bad reference there silently drops a dependency, so refuse it here.
  private static func validate(_ recipe: Mealplanning_Recipe) throws {
    let recipes = [recipe] + recipe.associatedRecipes
    let steps = recipes.flatMap(\.steps)
    guard !recipe.steps.isEmpty else { throw LoadError.noSteps }

    let productIDs = steps.flatMap(\.products).map(\.id)
    for ids in [recipes.map(\.id), steps.map(\.id), productIDs] {
      var seen: Set<String> = []
      for id in ids where !seen.insert(id).inserted {
        throw LoadError.duplicateID(id)
      }
    }

    let known = Set(productIDs)
    for step in steps {
      let used =
        step.ingredients.filter(\.hasRecipeStepProductID).map(\.recipeStepProductID)
        + step.instruments.filter(\.hasRecipeStepProductID).map(\.recipeStepProductID)
        + step.vessels.filter(\.hasRecipeStepProductID).map(\.recipeStepProductID)
      if let missing = used.first(where: { !known.contains($0) }) {
        throw LoadError.unknownProduct(step: step.id, productID: missing)
      }
    }
  }
}
