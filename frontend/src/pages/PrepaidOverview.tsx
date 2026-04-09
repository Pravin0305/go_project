import { Suspense, lazy, useEffect, useMemo, useState } from "react";
import BACKEND_URL from "@/config";

const Page = lazy(() => import("SuperAdmin/Page"));

type Period = "daily" | "monthly";

type Metric = {
    value: number;
    previous: number;
    delta: number;
};

type CountMetric = {
    value: number;
    previous: number;
    delta: number;
};

type RechargeUsageResponse = {
    period: Period;
    tz: string;
    total_recharge_collection: Metric;
    total_units_consumed_kwh: Metric;
    total_amount_deducted: Metric;
    no_of_transactions: CountMetric;
    recharges_processed: CountMetric;
    consumed_from_meters: CountMetric;
    deducted_from_consumers: CountMetric;
    transactions_from_consumers: CountMetric;
};

type ConsumptionDetailsRow = {
    sNo: number;
    meterNumber: string;
    consumerName: string;
    consumption: number;
    amount: number;
    dateTime: string;
};

type ConsumptionDetailsResponse = {
    data: ConsumptionDetailsRow[];
    pagination: {
        currentPage: number;
        totalPages: number;
        totalCount: number;
        limit: number;
        hasNextPage: boolean;
        hasPrevPage: boolean;
    };
};

const formatINR = (amount: number) =>
    new Intl.NumberFormat("en-IN", {
        style: "currency",
        currency: "INR",
        maximumFractionDigits: 0,
    }).format(Number.isFinite(amount) ? amount : 0);

const formatNumber = (n: number, fractionDigits = 2) =>
    Number.isFinite(n)
        ? n.toLocaleString("en-IN", { maximumFractionDigits: fractionDigits })
        : "0";

export default function PrepaidOverview() {
    const [selectedTimeRange, setSelectedTimeRange] = useState<"Daily" | "Monthly">("Daily");
    const period: Period = selectedTimeRange === "Monthly" ? "monthly" : "daily";

    const [data, setData] = useState<RechargeUsageResponse | null>(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);

    const [showRechargeModal, setShowRechargeModal] = useState(false);
    const [rechargeSubmitting, setRechargeSubmitting] = useState(false);
    const [rechargeError, setRechargeError] = useState<string | null>(null);
    const [rechargeForm, setRechargeForm] = useState<{ consumerId: string; amount: string }>({
        consumerId: "",
        amount: "",
    });

    const [walletLoading, setWalletLoading] = useState(false);
    const [walletBalance, setWalletBalance] = useState<number | null>(null);

    const [showBalanceModal, setShowBalanceModal] = useState(false);

    const [showProcessModal, setShowProcessModal] = useState(false);
    const [processSubmitting, setProcessSubmitting] = useState(false);
    const [processForm, setProcessForm] = useState<{ meterId: string; limit: string }>({
        meterId: "MTR-10001",
        limit: "500",
    });

    const fetchDashboard = async () => {
        setLoading(true);
        setError(null);
        try {
            const res = await fetch(
                `${BACKEND_URL}/dashboard/recharge-usage?period=${period}`,
                { headers: { "Content-Type": "application/json" } }
            );
            if (!res.ok) throw new Error(`HTTP ${res.status}`);
            const json = (await res.json()) as RechargeUsageResponse;
            setData(json);
        } catch (e) {
            setData(null);
            setError(e instanceof Error ? e.message : "Failed to load dashboard");
        } finally {
            setLoading(false);
        }
    };

    const fetchWalletBalance = async (consumerId: string) => {
        const id = consumerId.trim();
        if (!id) return;
        setWalletLoading(true);
        try {
            const res = await fetch(`${BACKEND_URL}/balance/${encodeURIComponent(id)}`, {
                headers: { "Content-Type": "application/json" },
            });
            if (!res.ok) throw new Error(`HTTP ${res.status}`);
            const json = (await res.json()) as { consumer_id: number; balance: number };
            setWalletBalance(typeof json.balance === "number" ? json.balance : 0);
        } catch (e) {
            setWalletBalance(null);
            setRechargeError(e instanceof Error ? e.message : "Failed to fetch balance");
        } finally {
            setWalletLoading(false);
        }
    };

    const processFormFields = useMemo(() => {
        return [
            {
                type: "input" as const,
                label: "Meter ID",
                name: "meterId",
                defaultValue: processForm.meterId,
                placeholder: "e.g. MTR-10001",
                required: true,
                onChange: (value: string) => setProcessForm((p) => ({ ...p, meterId: value })),
            },
            {
                type: "input" as const,
                label: "Limit",
                name: "limit",
                defaultValue: processForm.limit,
                placeholder: "e.g. 500",
                required: true,
                onChange: (value: string) => setProcessForm((p) => ({ ...p, limit: value })),
            },
        ];
    }, [processForm.limit, processForm.meterId]);

    const handleProcess = async () => {
        setProcessSubmitting(true);
        setRechargeError(null);
        try {
            const meterId = processForm.meterId.trim();
            if (!meterId) throw new Error("Invalid meter id");
            const limit = Number(processForm.limit);
            if (!Number.isFinite(limit) || limit <= 0) throw new Error("Invalid limit");

            const body: { limit: number } = { limit };

            const res = await fetch(`${BACKEND_URL}/process/${encodeURIComponent(meterId)}`, {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(body),
            });
            if (!res.ok) {
                const errJson = await res.json().catch(() => null);
                throw new Error(errJson?.error || `HTTP ${res.status}`);
            }

            await res.json().catch(() => null);
            setShowProcessModal(false);

            // After processing, wallet/usage data should change.
            if (rechargeForm.consumerId.trim()) {
                await fetchWalletBalance(rechargeForm.consumerId);
            }
            await fetchDashboard();
        } catch (e) {
            setRechargeError(e instanceof Error ? e.message : "Processing failed");
        } finally {
            setProcessSubmitting(false);
        }
    };

    const consumptionTableColumns = useMemo(
        () => [
            { key: "sNo", label: "S.No" },
            { key: "meterNumber", label: "Meter Number" },
            { key: "consumerName", label: "Consumer Name" },
            {
                key: "consumption",
                label: "Consumption (kWh)",
                align: "right" as const,
                render: (v: any) =>
                    v != null && Number.isFinite(Number(v)) ? Number(v).toFixed(3) : "-",
            },
            {
                key: "amount",
                label: "Amount",
                align: "right" as const,
                render: (v: any) => {
                    const n = typeof v === "number" ? v : Number(v);
                    return Number.isFinite(n)
                        ? new Intl.NumberFormat("en-IN", {
                              style: "currency",
                              currency: "INR",
                              maximumFractionDigits: 2,
                          }).format(n)
                        : "-";
                },
            },
            { key: "dateTime", label: "Date & Time" },
        ],
        []
    );

    const [consumptionTableData, setConsumptionTableData] = useState<ConsumptionDetailsRow[]>([]);
    const [consumptionLoading, setConsumptionLoading] = useState(false);
    const [consumptionPagination, setConsumptionPagination] = useState({
        currentPage: 1,
        totalPages: 1,
        totalCount: 0,
        limit: 10,
        hasNextPage: false,
        hasPrevPage: false,
    });

    const fetchConsumptionDetails = async (page = 1, limit = 10) => {
        setConsumptionLoading(true);
        try {
            const params = new URLSearchParams({
                page: String(page),
                limit: String(limit),
            });
            const res = await fetch(`${BACKEND_URL}/consumption-details?${params.toString()}`, {
                headers: { "Content-Type": "application/json" },
            });
            if (!res.ok) throw new Error(`HTTP ${res.status}`);
            const json = (await res.json()) as ConsumptionDetailsResponse;
            setConsumptionTableData(Array.isArray(json.data) ? json.data : []);
            setConsumptionPagination({
                currentPage: json.pagination?.currentPage ?? page,
                totalPages: json.pagination?.totalPages ?? 1,
                totalCount: json.pagination?.totalCount ?? 0,
                limit: json.pagination?.limit ?? limit,
                hasNextPage: json.pagination?.hasNextPage ?? false,
                hasPrevPage: json.pagination?.hasPrevPage ?? false,
            });
        } catch (e) {
            setConsumptionTableData([]);
            setConsumptionPagination({
                currentPage: 1,
                totalPages: 1,
                totalCount: 0,
                limit: 10,
                hasNextPage: false,
                hasPrevPage: false,
            });
            setRechargeError(e instanceof Error ? e.message : "Failed to load consumption details");
        } finally {
            setConsumptionLoading(false);
        }
    };

    useEffect(() => {
        fetchConsumptionDetails(1, consumptionPagination.limit);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const handleConsumptionPageChange = (page: number, limit?: number) => {
        fetchConsumptionDetails(page, limit ?? consumptionPagination.limit);
    };

    useEffect(() => {
        fetchDashboard();
    }, [period]);

    const cards = useMemo(() => {
        const rc = data?.total_recharge_collection;
        const uc = data?.total_units_consumed_kwh;
        const ad = data?.total_amount_deducted;

        const rp = data?.recharges_processed;
        const m = data?.consumed_from_meters;
        const dc = data?.deducted_from_consumers;

        return [
            {
                title: "Total Recharge Collection",
                value: formatINR(rc?.value ?? 0),
                icon: "icons/total-recharge-collection.svg",
                subtitle1: `vs. ${formatINR(rc?.previous ?? 0)} Previous`,
                subtitle2: `${rp?.value ?? 0} Recharges Processed`,
                comparisonValue: rc?.delta ?? 0,
                showTrend: true,
                previousValue: `vs. ${formatINR(rc?.previous ?? 0)} Previous`,
            },
            {
                title: "Total Units Consumed",
                value: `${formatNumber(uc?.value ?? 0, 2)} kWh`,
                icon: "icons/units-consumed.svg",
                subtitle1: `vs. ${formatNumber(uc?.previous ?? 0, 2)} kWh Previous`,
                subtitle2: `Consumed from ${m?.value ?? 0} Meters`,
                comparisonValue: uc?.delta ?? 0,
                showTrend: true,
                previousValue: `vs. ${formatNumber(uc?.previous ?? 0, 2)} kWh Previous`,
            },
            {
                title: "Total Amount Deducted",
                value: formatINR(ad?.value ?? 0),
                icon: "icons/amount-deducted.svg",
                subtitle1: `vs. ${formatINR(ad?.previous ?? 0)} Previous`,
                subtitle2: `Deducted from ${dc?.value ?? 0} Consumers`,
                comparisonValue: ad?.delta ?? 0,
                showTrend: true,
                previousValue: `vs. ${formatINR(ad?.previous ?? 0)} Previous`,
            },
            {
                title: "No. of Recharges",
                value: String(rp?.value ?? 0),
                icon: "icons/transactions.svg",
                subtitle1: `vs. ${rp?.previous ?? 0} Previous`,
                subtitle2: `Recharges Processed`,
                comparisonValue: rp?.delta ?? 0,
                showTrend: true,
                previousValue: `vs. ${rp?.previous ?? 0} Previous`,
            },
        ];
    }, [data]);

    const walletCard = useMemo(() => {
        const hasConsumer = rechargeForm.consumerId.trim().length > 0;
        const value =
            walletBalance == null ? (hasConsumer ? "—" : "Enter Consumer ID") : formatINR(walletBalance);
        return {
            title: "Wallet Balance",
            value,
            icon: "icons/wallet.svg",
            subtitle1: hasConsumer ? `Consumer ID: ${rechargeForm.consumerId.trim()}` : "Consumer not selected",
            subtitle2: "",
            showTrend: false,
        };
    }, [rechargeForm.consumerId, walletBalance]);

    const rechargeFormFields = useMemo(() => {
        return [
            {
                type: "input" as const,
                label: "Consumer ID",
                name: "consumerId",
                defaultValue: rechargeForm.consumerId,
                placeholder: "e.g. 1",
                required: true,
                onChange: (value: string) => setRechargeForm((p) => ({ ...p, consumerId: value })),
            },
            {
                type: "input" as const,
                label: "Amount",
                name: "amount",
                defaultValue: rechargeForm.amount,
                placeholder: "e.g. 100",
                required: true,
                onChange: (value: string) => setRechargeForm((p) => ({ ...p, amount: value })),
            },
        ];
    }, [rechargeForm.amount, rechargeForm.consumerId]);

    const balanceFormFields = useMemo(() => {
        return [
            {
                type: "input" as const,
                label: "Consumer ID",
                name: "consumerId",
                defaultValue: rechargeForm.consumerId,
                placeholder: "e.g. 1",
                required: true,
                onChange: (value: string) => setRechargeForm((p) => ({ ...p, consumerId: value })),
            },
        ];
    }, [rechargeForm.consumerId]);

    const handleRecharge = async () => {
        setRechargeSubmitting(true);
        setRechargeError(null);
        try {
            const consumer_id = Number(rechargeForm.consumerId);
            const amount = Number(rechargeForm.amount);
            if (!Number.isFinite(consumer_id) || consumer_id <= 0) throw new Error("Invalid consumer id");
            if (!Number.isFinite(amount) || amount <= 0) throw new Error("Invalid amount");

            const res = await fetch(`${BACKEND_URL}/recharge`, {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ consumer_id, amount }),
            });
            if (!res.ok) throw new Error(`HTTP ${res.status}`);
            await res.json().catch(() => null);

            setShowRechargeModal(false);
            await fetchWalletBalance(String(consumer_id));
            await fetchDashboard();
        } catch (e) {
            setRechargeError(e instanceof Error ? e.message : "Recharge failed");
        } finally {
            setRechargeSubmitting(false);
        }
    };

    return (
        <Suspense fallback={<div className="flex items-center justify-center h-screen">Loading...</div>}>
            <Page
                sections={[
                    ...(error || rechargeError
                        ? [
                              {
                                  layout: {
                                      type: "column" as const,
                                      gap: "gap-4",
                                      rows: [
                                          {
                                              layout: "column" as const,
                                              columns: [
                                                  {
                                                      name: "Error",
                                                      props: {
                                                          visibleErrors: [
                                                              ...(error ? [`Failed to load Recharge & Usage: ${error}`] : []),
                                                              ...(rechargeError ? [`Recharge/Wallet: ${rechargeError}`] : []),
                                                          ],
                                                          showRetry: true,
                                                          maxVisibleErrors: 2,
                                                          failedApis: [],
                                                      },
                                                  },
                                              ],
                                          },
                                      ],
                                  },
                              },
                          ]
                        : []),
                    {
                        layout: {
                            type: "column",
                            gap: "gap-4",
                            rows: [
                                {
                                    layout: "column",
                                    columns: [
                                        {
                                            name: "PageHeader",
                                            props: {
                                                title: "Prepaid Overview",
                                                onBackClick: () => {},
                                                buttons: [
                                                    {
                                                        label: "Recharge",
                                                        onClick: () => setShowRechargeModal(true),
                                                    },
                                                    {
                                                        label: "Process Consumption",
                                                        onClick: () => {
                                                            // Ensure defaults are set when opening.
                                                            setProcessForm((p) => ({
                                                                meterId: p.meterId || "MTR-10001",
                                                                limit: p.limit || "500",
                                                            }));
                                                            setShowProcessModal(true);
                                                        },
                                                    },
                                                    {
                                                        label: walletLoading ? "Checking..." : "Check Balance",
                                                        onClick: () => setShowBalanceModal(true),
                                                        loading: walletLoading,
                                                    },
                                                ],
                                            },
                                        },
                                    ],
                                },
                            ],
                        },
                    },
                    {
                        layout: {
                            type: "column",
                            gap: "gap-4",
                            rows: [
                                {
                                    layout: "grid",
                                    gridColumns: 4,
                                    gap: "gap-4",
                                    columns: [
                                        {
                                            name: "Card",
                                            props: {
                                                ...walletCard,
                                                bg: "bg-stat-icon-gradient",
                                                loading: walletLoading,
                                            },
                                        },
                                    ],
                                },
                            ],
                        },
                    },
                    {
                        layout: {
                            type: "column",
                            gap: "gap-4",
                            rows: [
                                {
                                    layout: "row",
                                    className: "items-center justify-between",
                                    columns: [
                                        {
                                            name: "Heading",
                                            props: {
                                                className: "text-lg font-semibold",
                                                children: "Recharge & Usage",
                                            },
                                        },
                                        {
                                            name: "TimeRangeSelector",
                                            props: {
                                                availableTimeRanges: ["Daily", "Monthly"],
                                                selectedTimeRange,
                                                handleTimeRangeChange: setSelectedTimeRange,
                                                className: "bg-background-secondary",
                                            },
                                        },
                                    ],
                                },
                                {
                                    layout: "grid",
                                    gridColumns: 4,
                                    gap: "gap-4",
                                    columns: cards.map((card) => ({
                                        name: "Card",
                                        props: {
                                            ...card,
                                            bg: "bg-stat-icon-gradient",
                                            loading,
                                        },
                                    })),
                                },
                            ],
                        },
                    },
                    {
                        layout: {
                            type: "column" as const,
                            gap: "gap-4",
                            rows: [
                                {
                                    layout: "row" as const,
                                    columns: [
                                        {
                                            name: "Modal",
                                            props: {
                                                isOpen: showRechargeModal,
                                                onClose: () => {
                                                    setShowRechargeModal(false);
                                                    setRechargeError(null);
                                                },
                                                title: "Recharge Wallet",
                                                size: "md",
                                                showForm: true,
                                                formFields: rechargeFormFields,
                                                onSave: handleRecharge,
                                                saveButtonLabel: rechargeSubmitting ? "Recharging..." : "Recharge",
                                                cancelButtonLabel: "Cancel",
                                                cancelButtonVariant: "secondary",
                                                gridLayout: {
                                                    gridRows: 2,
                                                    gridColumns: 1,
                                                    gap: "gap-4",
                                                },
                                            },
                                        },
                                    ],
                                },
                            ],
                        },
                    },
                    {
                        layout: {
                            type: "column",
                            gap: "gap-4",
                            rows: [
                                {
                                    layout: "grid",
                                    gridColumns: 1,
                                    className: "pb-4",
                                    columns: [
                                        {
                                            name: "Table",
                                            props: {
                                                data: consumptionTableData,
                                                columns: consumptionTableColumns,
                                                loading: consumptionLoading,
                                                showDownload: true,
                                                serverPagination: consumptionPagination,
                                                onPageChange: handleConsumptionPageChange,
                                                searchable: true,
                                                pagination: true,
                                                rowsPerPageOptions: [5, 10, 15, 25],
                                                initialRowsPerPage: 10,
                                                emptyMessage: "No consumption details found",
                                                showHeader: true,
                                                headerTitle: "Consumption Details",
                                            },
                                        },
                                    ],
                                },
                            ],
                        },
                    },
                    {
                        layout: {
                            type: "column" as const,
                            gap: "gap-4",
                            rows: [
                                {
                                    layout: "row" as const,
                                    columns: [
                                        {
                                            name: "Modal",
                                            props: {
                                                isOpen: showBalanceModal,
                                                onClose: () => {
                                                    setShowBalanceModal(false);
                                                    setRechargeError(null);
                                                },
                                                title: "Check Wallet Balance",
                                                size: "md",
                                                showForm: true,
                                                formFields: balanceFormFields,
                                                onSave: async () => {
                                                    await fetchWalletBalance(rechargeForm.consumerId);
                                                    setShowBalanceModal(false);
                                                },
                                                saveButtonLabel: walletLoading ? "Checking..." : "Check",
                                                cancelButtonLabel: "Cancel",
                                                cancelButtonVariant: "secondary",
                                                gridLayout: {
                                                    gridRows: 1,
                                                    gridColumns: 1,
                                                    gap: "gap-4",
                                                },
                                            },
                                        },
                                    ],
                                },
                            ],
                        },
                    },
                    {
                        layout: {
                            type: "column" as const,
                            gap: "gap-4",
                            rows: [
                                {
                                    layout: "row" as const,
                                    columns: [
                                        {
                                            name: "Modal",
                                            props: {
                                                isOpen: showProcessModal,
                                                onClose: () => {
                                                    setShowProcessModal(false);
                                                    setRechargeError(null);
                                                },
                                                title: "Process Consumption",
                                                size: "md",
                                                showForm: true,
                                                formFields: processFormFields,
                                                onSave: handleProcess,
                                                saveButtonLabel: processSubmitting ? "Processing..." : "Process",
                                                cancelButtonLabel: "Cancel",
                                                cancelButtonVariant: "secondary",
                                                gridLayout: {
                                                    gridRows: 2,
                                                    gridColumns: 1,
                                                    gap: "gap-4",
                                                },
                                            },
                                        },
                                    ],
                                },
                            ],
                        },
                    },
                ]}
            />
        </Suspense>
    );
}

