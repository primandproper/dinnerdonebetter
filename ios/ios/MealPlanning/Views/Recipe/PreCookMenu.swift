//
//  PreCookMenu.swift
//  ios
//
//  Hands, ingredients and equipment, checked in any order or not at all. Nothing here stops
//  the cook from cooking; it only says whether they are ready.
//

import SwiftUI

struct PreCookStatus: Equatable {
  struct Tally: Equatable {
    var checked: Int
    var needed: Int
    var missing: Int { needed - checked }
    var isDone: Bool { missing <= 0 }
  }

  var handsWashed: Bool
  var ingredients: Tally
  var equipment: Tally

  var isReady: Bool { handsWashed && ingredients.isDone && equipment.isDone }

  var summary: String {
    guard !isReady else { return "Good to go" }
    var left: [String] = []
    if !handsWashed { left.append("wash hands") }
    if !ingredients.isDone {
      left.append("\(ingredients.missing) ingredient\(ingredients.missing == 1 ? "" : "s")")
    }
    if !equipment.isDone { left.append("\(equipment.missing) equipment") }
    return "Not ready: " + left.joined(separator: ", ")
  }
}

/// Opens the menu, and shows where things stand without opening it.
struct PreCookCard: View {
  let status: PreCookStatus
  let sittingName: String?
  let action: () -> Void

  var body: some View {
    Button(action: action) {
      HStack(spacing: 12) {
        Image(systemName: status.isReady ? "checkmark.circle.fill" : "checklist")
          .font(.title2)
          .foregroundColor(status.isReady ? .green : .orange)
        VStack(alignment: .leading, spacing: 2) {
          Text("Before You Cook")
            .font(.headline)
            .foregroundColor(.primary)
          if let sittingName {
            Text(sittingName)
              .font(.caption)
              .foregroundColor(.secondary)
          }
          Text(status.summary)
            .font(.subheadline)
            .foregroundColor(status.isReady ? .green : .secondary)
        }
        .multilineTextAlignment(.leading)
        Spacer()
        Image(systemName: "chevron.right")
          .font(.caption)
          .foregroundColor(.secondary)
      }
      .padding()
      .background(Color(.systemGray6))
      .cornerRadius(12)
      .contentShape(Rectangle())
    }
    .buttonStyle(.plain)
    .accessibilityElement(children: .combine)
    .accessibilityIdentifier("pre-cook-card")
  }
}

struct PreCookMenu<Ingredients: View, Equipment: View>: View {
  @Environment(\.dismiss) private var dismiss

  let status: PreCookStatus
  let sittingName: String?
  @Binding var handsWashed: Bool
  @ViewBuilder let ingredients: () -> Ingredients
  @ViewBuilder let equipment: () -> Equipment

  var body: some View {
    NavigationStack {
      List {
        Section {
          Label(
            status.isReady ? "Good to go" : "Not ready yet",
            systemImage: status.isReady ? "checkmark.circle.fill" : "circle.dashed"
          )
          .font(.title3.bold())
          .foregroundColor(status.isReady ? .green : .orange)
          .accessibilityIdentifier("pre-cook-status")
        }

        Section {
          Button {
            handsWashed.toggle()
          } label: {
            row("Wash your hands", isDone: handsWashed, detail: nil)
          }
          .buttonStyle(.plain)
          .accessibilityAddTraits(handsWashed ? .isSelected : [])

          NavigationLink {
            page("Ingredients", content: ingredients)
          } label: {
            row(
              "Ingredients", isDone: status.ingredients.isDone, detail: detail(status.ingredients))
          }

          NavigationLink {
            page("Equipment", content: equipment)
          } label: {
            row("Equipment", isDone: status.equipment.isDone, detail: detail(status.equipment))
          }
        } footer: {
          if let sittingName {
            Text(
              "This covers “\(sittingName)”. Once every step of that is checked off, it covers the rest of the recipe."
            )
          }
        }
      }
      .navigationTitle("Before You Cook")
      .navigationBarTitleDisplayMode(.inline)
      .toolbar {
        ToolbarItem(placement: .confirmationAction) {
          Button("Done") { dismiss() }
        }
      }
    }
  }

  private func detail(_ tally: PreCookStatus.Tally) -> String {
    tally.needed == 0 ? "None needed" : "\(tally.checked) of \(tally.needed)"
  }

  private func row(_ title: String, isDone: Bool, detail: String?) -> some View {
    HStack(spacing: 12) {
      Image(systemName: isDone ? "checkmark.circle.fill" : "circle")
        .font(.title3)
        .foregroundColor(isDone ? .green : .gray)
      Text(title)
      Spacer()
      if let detail {
        Text(detail)
          .foregroundColor(.secondary)
      }
    }
    .frame(minHeight: 44)
    .contentShape(Rectangle())
  }

  private func page(_ title: String, content: () -> some View) -> some View {
    ScrollView {
      content()
        .frame(maxWidth: .infinity, alignment: .leading)
    }
    .navigationTitle(title)
    .navigationBarTitleDisplayMode(.inline)
  }
}
