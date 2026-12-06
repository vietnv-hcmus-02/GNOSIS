describe('Knowledge CRUD', () => {
  it('creates, reads, searches, edits, and deletes a knowledge node', () => {
    cy.visit('/knowledge');
    cy.contains('Create Knowledge').click();

    cy.get('input[formControlName="title"]').type('Java Overview');
    cy.get('input[formControlName="summary"]').type('Introduction to Java');
    cy.get('textarea[formControlName="content"]').type('# Java Overview\n\nA **clear** introduction.');
    cy.contains('button', 'Save').click();

    cy.contains('Java Overview');
    cy.visit('/knowledge');
    cy.get('input[aria-label="Search knowledge"]').type('Java');
    cy.contains('Java Overview');

    cy.contains('Java Overview').click();
    cy.contains('Edit').click();
    cy.get('input[formControlName="summary"]').clear().type('Updated Java summary');
    cy.contains('button', 'Save').click();
    cy.contains('Updated Java summary');

    cy.on('window:confirm', () => true);
    cy.contains('button', 'Delete').click();
    cy.visit('/knowledge');
    cy.contains('No knowledge found');
  });
});
