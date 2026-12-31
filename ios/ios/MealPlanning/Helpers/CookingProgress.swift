//
//  CookingProgress.swift
//  ios
//
//  Everything needed to pick a recipe up where it was left, which can be a day later.
//

import Foundation

struct CookingProgress: Codable, Equatable {
  var completedSteps: Set<String> = []
  var stepTimerStartTimes: [String: Date] = [:]
  var completedStepCompletionConditions: Set<String> = []
  var completedStepTimers: Set<String> = []
  var checkedIngredients: Set<String> = []
  var checkedEquipment: Set<String> = []
  var selectedIngredientOptions: [String: UInt32] = [:]
  var scale: Float?

  /// Progress older than this may belong to an earlier batch, so the cook is asked about it.
  static let staleAfter: TimeInterval = 7 * 24 * 60 * 60

  /// The keys progress is tracked by, for every step including the embedded recipes'.
  static func stepKeys(in recipe: Mealplanning_Recipe) -> Set<String> {
    Set(
      (recipe.associatedRecipes + [recipe]).flatMap { owner in
        owner.steps.map { "\(owner.id):\($0.id)" }
      })
  }

  var hasStartedCooking: Bool {
    !completedSteps.isEmpty || !stepTimerStartTimes.isEmpty || !completedStepTimers.isEmpty
      || !completedStepCompletionConditions.isEmpty
  }

  func isFinished(_ recipe: Mealplanning_Recipe) -> Bool {
    completedSteps.isSuperset(of: Self.stepKeys(in: recipe))
  }

  static func load(from url: URL) -> CookingProgress? {
    guard let data = try? Data(contentsOf: url) else { return nil }
    return try? JSONDecoder().decode(CookingProgress.self, from: data)
  }

  static func lastSaved(at url: URL) -> Date? {
    (try? FileManager.default.attributesOfItem(atPath: url.path))?[.modificationDate] as? Date
  }

  func save(to url: URL) throws {
    try FileManager.default.createDirectory(
      at: url.deletingLastPathComponent(), withIntermediateDirectories: true)
    try JSONEncoder().encode(self).write(to: url, options: .atomic)
  }
}

// In an extension to keep the memberwise initializer.
extension CookingProgress {
  /// Anything a file lacks gets its default, so a new field never costs saved progress.
  init(from decoder: Decoder) throws {
    let values = try decoder.container(keyedBy: CodingKeys.self)
    func value<T: Decodable>(_ key: CodingKeys, default fallback: T) throws -> T {
      try values.decodeIfPresent(T.self, forKey: key) ?? fallback
    }
    self.init(
      completedSteps: try value(.completedSteps, default: []),
      stepTimerStartTimes: try value(.stepTimerStartTimes, default: [:]),
      completedStepCompletionConditions: try value(
        .completedStepCompletionConditions, default: []),
      completedStepTimers: try value(.completedStepTimers, default: []),
      checkedIngredients: try value(.checkedIngredients, default: []),
      checkedEquipment: try value(.checkedEquipment, default: []),
      selectedIngredientOptions: try value(.selectedIngredientOptions, default: [:]),
      scale: try values.decodeIfPresent(Float.self, forKey: .scale)
    )
  }
}
