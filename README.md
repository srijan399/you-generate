1. Define the Minimum Viable Product (MVP).
   Deliverable:
   - User enters password length.
   - Program generates a random password.
   - Program prints the password.

   Example:
   Enter length: 12
   Generated Password: aK9#xP2!mQr$

---

2. Decide what inputs the user can provide.
   Deliverable:
   - Password length
   - Include uppercase? (Y/N)
   - Include lowercase? (Y/N)
   - Include numbers? (Y/N)
   - Include symbols? (Y/N)

---

3. Create character pools.
   Deliverable:
   - Lowercase letters
   - Uppercase letters
   - Digits
   - Symbols

   Think:
   lowercase := "abcdefghijklmnopqrstuvwxyz"
   uppercase := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
   digits := "0123456789"
   symbols := "!@#$%^&\*"

---

4. Build the final character pool.
   Deliverable:
   - Combine selected pools into one string.

   Example:
   User chooses:
   - Uppercase
   - Lowercase
   - Numbers

   Final pool:
   abc...xyzABC...XYZ0123456789

---

5. Create the password generation logic.
   Deliverable:
   - Generate N random characters.
   - Append each character to the password.

   Questions:
   - How do I generate a random index?
   - How do I pick a character from the pool?

---

6. Add validation.
   Deliverable:
   - Length > 0
   - At least one character category selected

   Handle:
   - Length = 0
   - Empty character pool

---

7. Organize the code.
   Deliverable:
   - Input function
   - Password generation function
   - Output/display function

---

8. Test multiple cases.
   Deliverable:
   - Length 4
   - Length 10
   - Length 50
   - Lowercase only
   - All character types

---

9. Bonus Feature #1
   Deliverable:
   - Guarantee at least one character from each selected category.

   Example:
   If user selects:
   - Uppercase
   - Numbers

   Password should always contain:
   - At least 1 uppercase
   - At least 1 number

---

10. Bonus Feature #2
    Deliverable:
    - Strength indicator

    Weak
    Medium
    Strong

---

11. Bonus Feature #3
    Deliverable:
    - Copy password to clipboard

---

Expected Final Deliverables

Version 1:
✅ Password length input
✅ Random password generation
✅ Character category selection
✅ Validation

Version 2:
✅ Guaranteed character categories
✅ Password strength indicator

Version 3:
✅ Clipboard support
✅ Better CLI UX

Idiomatic Go Direction:

- Create a PasswordConfig struct for user options.
- Keep password generation in a separate package/function.
- Build the password using []byte.
- Use rand.IntN() for character selection.
- Keep main() focused on input/output orchestration.
