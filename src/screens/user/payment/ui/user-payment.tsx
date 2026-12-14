"use client";
import { CreditCard, Download } from "lucide-react";
import { useState } from "react";

import { PaymentHistoryTable } from "@/widgets/payment";
import { paymentSummary, paymentTransactions } from "@/entities/payment";
import { Button, Container, TitlePage } from "@/shared/components";

import { paymentPageText } from "../constants/payment-page-text";

import { PaymentDetails } from "./payment-details";
import { PaymentSummaryCards } from "./payment-summary-cards";

export const UserPayment = () => {
  const [isDetailsOpen, setIsDetailsOpen] = useState(true);

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <TitlePage eyebrow={paymentPageText.eyebrow} title={paymentPageText.title} />

          <div className="flex flex-wrap items-center gap-2">
            <Button type="button" variant="outline" size="sm" className="gap-2">
              <Download />
              {paymentPageText.actLabel}
            </Button>

            <Button
              type="button"
              size="sm"
              className="gap-2 bg-emerald-800 text-white hover:bg-emerald-900"
            >
              <CreditCard />
              {paymentPageText.payAction} ({paymentSummary.debtAmount})
            </Button>
          </div>
        </div>

        <PaymentSummaryCards summary={paymentSummary} />

        <PaymentDetails
          isDetailsOpen={isDetailsOpen}
          onToggle={() => setIsDetailsOpen((prev) => !prev)}
        />

        <PaymentHistoryTable transactions={paymentTransactions} summary={paymentSummary} />
      </div>
    </Container>
  );
};
