---
title: GL JV AI Credit Card Commission
description: Journal Voucher by AI - AI Credit Card Commission Automation
published: true
date: 2026-07-02T07:38:34Z
tags:
  - carmen_cloud
  - documentation
  - ai
  - gl
editor: markdown
dateCreated: 2026-07-02T07:38:34Z
weight: 3
---

# Journal Voucher by AI

## 1. ภาพรวมการทำงาน (Overview)

ฟีเจอร์ **AI Credit Card Commission Automation** เป็นระบบช่วยบันทึกบัญชีโดยใช้เทคโนโลยี AI ในการสแกนและอ่านข้อมูลใบเสร็จรับเงิน/ใบกำกับภาษีค่าธรรมเนียมบัตรเครดิตจากธนาคารโดยอัตโนมัติ เพื่อนำมาจัดทำเอกสารใบสำคัญทั่วไป (**Journal Voucher - JV**) รวมถึงบันทึกและส่งข้อมูลภาษีซื้อเข้าสู่ระบบรายงานภาษีในโมดูล **Input Tax Reconciliation** ของระบบ Carmen ERP โดยอัตโนมัติ ช่วยลดข้อผิดพลาดในการคีย์ข้อมูล และลดเวลาการทำงานได้อย่างมีประสิทธิภาพ

## 2. เงื่อนไขก่อนเริ่มใช้งาน (Prerequisites)

- ผู้ใช้งานต้องได้รับสิทธิ์การเข้าถึงเมนู **Carmen AI** และโมดูล **General Ledgers** และ **Journal Voucher** ได้
- การ upload เอกสาร 1 ครั้ง คือการบันทึกใบกำกับภาษีต่อ 1 ใบ
- ต้องเตรียมไฟล์สแกนหรือรูปถ่ายใบเสร็จรับเงิน/ใบกำกับภาษีค่าธรรมเนียมบัตรเครดิตจากธนาคาร
- รองรับไฟล์ประเภท **JPG, PNG, PDF** 	ขนาดไม่เกิน **5 MB** ต่อไฟล์

## 3. ขั้นตอนการทำงานอย่างละเอียด (Step-by-Step)

### ขั้นตอนที่ 1: การอัปโหลดเอกสารรายงาน (Upload File)

1. เข้าสู่ระบบ **Carmen Cloud** ไปที่ module **General Ledger**
2. เลือก function **Journal Voucher**
3. ระบบจะแสดงปุ่ม **AI** อยู่ด้านขวามือ

![Journal Voucher AI button](./gl-jv-ai-credit-card-commission-assets/01-journal-voucher-ai-button.png)

4. เมื่อระบบทำการตรวจสอบสิทธิ์การใช้งานเสร็จสิ้น (**Authenticating**) จะแสดงหน้าจอหลักสำหรับอัปโหลดในหน้า **AI Credit Card Commission Automation**

![Upload File screen](./gl-jv-ai-credit-card-commission-assets/02-upload-file.png)

5. ใน Step 1 **Upload File** คลิกปุ่ม **Browse File** หรือทำการลากไฟล์รายงานค่าธรรมเนียมบัตรเครดิต เช่น `Kasikorn.png` มาวางในบริเวณกล่องอัปโหลด
   - สำหรับไฟล์ PDF จากธนาคารที่ติด lock password ระบบจะแสดงหน้าต่างให้กรอก password
   - จากนั้นกด **Unlock** เพื่อดำเนินการต่อ

![Password-protected PDF dialog](./gl-jv-ai-credit-card-commission-assets/03-password-protected-pdf.png)

6. ระบบจะทำการอ่านข้อมูลจากเอกสารที่ upload

### ขั้นตอนที่ 2: ตรวจสอบข้อมูลจากการสแกน (Review Data)

1. เมื่อระบบวิเคราะห์ข้อมูลเสร็จสิ้น จะสลับมาที่ Step 2 **Review Data** โดยอัตโนมัติ
2. ตรวจสอบข้อมูลในส่วน **Header Information** ว่าถูกต้องตรงกับใบกำกับภาษีหรือไม่ เช่น
   - วันที่ประมวลผล (**Input Date**)
   - ธนาคาร (**Bank Name**)
   - ชื่อเอกสาร (**Doc. Name**)
   - วันที่เอกสาร (**Doc. Date**)
   - เลขที่เอกสาร (**Doc. No**)
   - ชื่อบริษัท (**Company Name**)
   - เลขที่ประจำตัวผู้เสียภาษี (**Tax ID**)
3. เลื่อนลงมาตรวจสอบส่วนตารางรายละเอียด (**Details**) และยอดสรุป (**Total Summary**) ประกอบด้วย
   - ยอดเงินรูดรวมทั้งหมด (**Amount / Pay Amt**)
   - ยอดเงินค่าธรรมเนียมบัตรเครดิต (**Commission Amt**)
   - ยอดเงินภาษีมูลค่าเพิ่ม (**Tax Amt**)
   - ยอดเงินสุทธิที่จะเข้าบัญชีธนาคาร (**Net Amt**)
4. เมื่อตรวจสอบความถูกต้องของข้อมูลตัวเลขเรียบร้อยแล้ว ให้คลิกปุ่ม **+ Next (Review Accounting)** ที่มุมขวาล่างเพื่อดำเนินการต่อ

![Review Data screen](./gl-jv-ai-credit-card-commission-assets/04-review-data.jpg)

### ขั้นตอนที่ 3: ตรวจสอบผังบัญชีและการตั้งค่า (Accounting Review & Account Mapping)

1. ระบบจะแสดงแท็บขั้นตอน **Accounting Review** เพื่อให้ตรวจสอบรายการบันทึกสมุดรายวันทั่วไป (**Journal Concept**)
2. หากข้อมูล account code mapping ครบถ้วน สามารถกดปุ่ม **Confirm and Submit** เพื่อไปทำงานต่อในขั้นตอนที่ 4 ได้เลย

![Accounting Review screen](./gl-jv-ai-credit-card-commission-assets/05-accounting-review.png)

3. หากระบบแสดงแถบคำเตือนสีส้มว่า **A Missing account mapping for: บัตรเครดิต/เดบิต** และมีแถวผังบัญชีแสดงสถานะสีแดงว่า **MISSING** ให้ผู้ใช้งานทำการจับคู่ผังบัญชีก่อน โดยคลิกปุ่ม **Edit Mapping** หรือปุ่ม **Mapping Settings**
4. หน้า Account Mapping Configuration เปิดในแท็บใหม่ กด Save & Close แล้วกลับมาที่แท็บเดิม ให้ดำเนินการดังนี้
   - ข้อมูล mapping จะถูกเก็บแยกกันตาม **Bank**
   - Field ที่สามารถปรับแก้ไขได้
     - **File Prefix**: สามารถกำหนด Prefix ที่ต้องการบันทึกในระบบได้
     - **Description**: ให้พิมพ์รายละเอียดเอกสาร เช่น `Credit Card Commission` แล้วผู้ใช้เลือกเองว่าจะต่อท้ายด้วย Document date, Tax invoice no. หรือ Bank name และมีช่อง File Source เพิ่มเข้ามา
   - **Company Information** ใช้สำหรับการบันทึกข้อมูลของเอกสารใบกำกับภาษีซื้อ ระบบจะอ่านข้อมูลจากเอกสารมาใส่ให้ แต่สามารถแก้ไขให้ถูกต้องได้
     - **Company Name**
     - **Tax ID**
     - **Branch No**
     - **Address**
5. ที่ส่วน **Account Code Mapping** ด้านล่าง จะพบรายการเครดิตที่ยังไม่ได้จับคู่ผังบัญชี โดยต้องทำการ mapping **Department Code** และ **Account Code** ตามรายละเอียดดังนี้
   - Debit - Credit card commission
   - Debit - Input Tax
   - Debit - Bank Account

![Account Mapping Configuration](./gl-jv-ai-credit-card-commission-assets/06-account-mapping-configuration.png)

6. รายการ **Credit · Account Receivable / Bank (กดที่ชื่อแถว)** จะมีแถบแจ้งเตือนสีแดงว่า **Required for this scan** ให้คลิกที่ปุ่มนั้น
7. หน้าต่าง **Map payment types** จะปรากฏขึ้นมา
   - คลิกเลือกหรือพิมพ์ค้นหาแผนกที่ช่องแผนก (**Department Code**) เช่น พิมพ์ค้นหาและระบุแผนก `GEN`
   - คลิกเลือกหรือพิมพ์ค้นหารหัสบัญชีที่ช่องรหัสบัญชี (**Account Code**) เช่น พิมพ์คำว่า `visa` แล้วเลือกรหัสบัญชีลูกหนี้บัตรเครดิต `1021004 A/R - Visa Card`
   - เมื่อระบุข้อมูลครบถ้วนแล้ว ให้คลิกปุ่ม **OK**

![Select Payment Types for Account Receivable](./gl-jv-ai-credit-card-commission-assets/07-select-payment-types-account-receivable.png)

8. หลังจากปุ่มสถานะสีแดงเปลี่ยนเป็นสถานะสีน้ำเงินพร้อมข้อความ **All 1 items mapped.** ให้ตรวจสอบและคลิกปุ่ม **Save & Close** ที่ด้านล่าง

### ขั้นตอนที่ 4: การบันทึกและส่งข้อมูลเอกสาร Journal Voucher (JV)

1. ระบบจะนำคุณกลับมายังหน้าจอตรวจสอบโครงสร้างสมุดรายวัน (**Journal Concept**) อีกครั้ง ซึ่งข้อมูลรหัสบัญชีที่เคยขึ้นคำว่า **MISSING** จะได้รับการเติมเต็มและลงบัญชีเดบิต/เครดิตครบถ้วนตามมาตรฐานบัญชี
2. คลิกปุ่ม **Confirm and Submit** ที่มุมขวาล่างเพื่อยืนยันการบันทึกรายการ

![Accounting Review Confirm and Submit](./gl-jv-ai-credit-card-commission-assets/08-accounting-review-confirm-submit.png)

3. ป๊อปอัปแจ้งสถานะการบันทึกสำเร็จจะปรากฏขึ้น: **JV Saved Successfully!** ระบุเลขที่เอกสารบันทึกเข้าสู่ระบบ เช่น เลขที่ใบสำคัญ `31125E00032711`
4. การตรวจสอบเพิ่มเติม (**Optional**): หากต้องการตรวจสอบรายละเอียดเอกสาร JV บนระบบหลัก สามารถคลิกปุ่ม **View JV** ได้ทันที ระบบจะสลับไปหน้าจอ **Journal Voucher** ของระบบ ERP โดยแสดงการลงบัญชีแยกประเภทอย่างละเอียด
5. เมื่อตรวจสอบเรียบร้อยแล้ว ให้คลิกปุ่มเพื่อดำเนินการขั้นตอนถัดไป คือ **Proceed to Input Tax Reconciliation**

![JV Saved Successfully dialog](./gl-jv-ai-credit-card-commission-assets/09-jv-saved-successfully.png)

### ขั้นตอนที่ 5: การกระทบยอดภาษีซื้อ (Input Tax Reconciliation)

1. ระบบจะสลับเข้าสู่ขั้นตอนสุดท้ายคือ **Input Tax Reconciliation** เพื่อทำหน้าที่ลงบันทึกใบกำกับภาษีซื้อนี้เข้าระบบภาษี
2. ระบบจะจัดเตรียมข้อมูลเอกสารภาษีซื้อ โดยข้อมูล **Source** เป็น `ACTX` และระบุวันที่ ยอด Net, VAT, Total ให้ตรงตามเอกสารอัตโนมัติ ให้ตรวจสอบความเรียบร้อยของรายการในตาราง
3. คลิกปุ่ม **+ Add Input Tax** ที่อยู่มุมขวาล่างเพื่อส่งรายการภาษีนี้เข้าระบบรายงานภาษีซื้อ

![Input Tax Reconciliation screen](./gl-jv-ai-credit-card-commission-assets/10-input-tax-reconciliation.png)

4. ระบบจะขึ้นหน้าต่างคำถามเพื่อยืนยันรายการ ให้คลิกปุ่ม **Confirm**

![Add Input Tax confirmation dialog](./gl-jv-ai-credit-card-commission-assets/11-add-input-tax-confirm.png)

5. เมื่อเสร็จสิ้นกระบวนการ จะขึ้นแถบแจ้งเตือนสีเขียวที่มุมบนขวาว่า **Input Tax Reconciliation added successfully** และระบบจะสลับกลับมาที่หน้าอัปโหลดเอกสารหลักเพื่อรองรับการทำงานในรอบถัดไป

### ขั้นตอนที่ 6: ตรวจสอบผลลัพธ์ในระบบ ERP หลัก (Final Verification)

1. หากต้องการตรวจเช็ครายการภาษีซื้อที่พึ่งถูกส่งเข้ามาอย่างเป็นทางการ ให้กลับไปยังหน้าแดชบอร์ดหลักของ Carmen ERP
2. ไปที่แถบเมนูซ้ายมือ เลือก **Accounts Payable > Procedure > Input Tax Reconciliation**
3. บนป๊อปอัปที่ขึ้นมา ให้เลือกช่วงเวลาภาษี (**Tax Period**) ให้ตรงกับเอกสาร คุณจะพบกับรายการใบกำกับภาษีที่ได้สร้างจากระบบอัตโนมัติ โดยระบุแหล่งที่มาชัดเจนเป็นแผนก `ACTX` เลขที่ใบกำกับภาษี และผู้จำหน่ายอย่างถูกต้องสมบูรณ์ พร้อมนำไปจัดส่งรายงานภาษีซื้อประจำงวดต่อไป

## 4. สิ่งที่ต้องระวังและข้อผิดพลาดที่พบบ่อย (Warning & Common Errors)

### ปัญหารหัสผังบัญชีขึ้นสถานะสีแดง MISSING

**สาเหตุ:** เกิดจากการนำเข้าเอกสารสำหรับผู้จำหน่าย หรือประเภทการชำระเงินประเภทรูดบัตรนั้นเป็นครั้งแรก ทำให้ระบบยังไม่มีการตั้งค่าการเชื่อมผังบัญชี (**Mapping Rules**)

**วิธีแก้ไข:** ให้คลิกที่ปุ่ม **Edit Mapping** และทำการกำหนดแผนก (**Department Code**) และรหัสผังบัญชีลูกหนี้บัตรเครดิตให้เรียบร้อย ข้อมูลจะถูกจดจำไว้ใช้งานอัตโนมัติในครั้งต่อไป

### กรณีข้อมูลบนใบกำกับภาษีที่ระบบ AI อ่านมาคลาดเคลื่อน

**วิธีแก้ไข:** ก่อนที่จะกดยืนยันบันทึกเอกสารในขั้นตอนที่ 2 และขั้นตอนที่ 3 แนะนำให้ตรวจสอบฟิลด์ที่มีข้อมูลสำคัญอย่างละเอียด โดยผู้ใช้งานสามารถพิมพ์แก้ไขค่าต่าง ๆ บนหน้าจอก่อนบันทึกส่งข้อมูลได้โดยตรง

## 5. คำถามที่พบบ่อย (FAQ for AI Retrieval)

### Q: ระบบ AI OCR รองรับรูปแบบไฟล์เอกสารชนิดใดบ้าง และจำกัดขนาดเท่าใด?

A: รองรับรูปแบบรูปภาพ เช่น `.png`, `.jpg` รวมถึงเอกสารประเภท `.pdf` ขนาดไฟล์สูงสุดต่อการประมวลผลหนึ่งครั้งต้อง	ไม่เกิน **5 MB** ต่อไฟล์

### Q: หากลงรายละเอียดสมุดรายวัน (JV) ผิดพลาด สามารถตามแก้ไขในภายหลังได้หรือไม่?

A: เอกสารที่ถูกบันทึกสำเร็จและส่งเข้าไปยัง Carmen GL แล้ว หากต้องการแก้ไข จะต้องดำเนินการผ่านโมดูลหลักของระบบบัญชีแยกประเภททั่วไป (**General Ledger**) ด้วยสิทธิ์ผู้ใช้งานที่มีสิทธิ์ในการจัดการเอกสารสมุดรายวัน (**Journal Voucher**) เพื่อทำการแก้ไขข้อมูลหรือยกเลิกรายการต่อไป

### Q: เพราะเหตุใดข้อมูลภาษีซื้อที่ทำการส่งเข้ามาถึงไม่แสดงในระบบกระทบยอดภาษีซื้อในงวดปัจจุบัน?

A: กรุณาตรวจสอบตัวกรองรอบบัญชีภาษี (**Tax Period**) ในหน้าจอ **Input Tax Reconciliation** ว่าสอดคล้องกับวันที่ระบุในใบกำกับภาษีซื้อที่นำเข้าหรือไม่ เนื่องจากระบบจะจัดระเบียบและนำเข้าข้อมูลแยกตามช่วงงวดภาษีที่ระบุบนหัวเอกสารจริงเสมอ เช่น เอกสารออกวันที่ `31/12/2025` รายการจะแสดงอยู่ภายใต้ **Tax Period เดือน 12/2025**
